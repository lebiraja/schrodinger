/*
 * Tests for the window and font patches. Runs inside a throwaway Wine prefix, see test.sh.
 * SPDX-License-Identifier: LGPL-2.1-or-later
 */
#define COBJMACROS
#include <initguid.h>
#include <windows.h>
#include <dwrite.h>
#include <stdio.h>

static int failures;
#define ok(cond, ...) do { if (!(cond)) { failures++; printf("FAIL line %d: ", __LINE__); printf(__VA_ARGS__); printf("\n"); } } while (0)

static void pump(DWORD ms)
{
    DWORD end = GetTickCount() + ms;
    MSG msg;

    while ((int)(end - GetTickCount()) > 0)
    {
        while (PeekMessageW(&msg, 0, 0, 0, PM_REMOVE)) DispatchMessageW(&msg);
        Sleep(10);
    }
}

/* WS_POPUP windows have no frame, so window and client coordinates are the same. */
static HWND create(DWORD ex_style, int x, int y, int w, int h, HBRUSH brush)
{
    static int count;
    WNDCLASSW cls = {0};
    WCHAR name[16];

    wsprintfW(name, L"test%d", count++);
    cls.lpfnWndProc = DefWindowProcW;
    cls.lpszClassName = name;
    cls.hbrBackground = brush;
    RegisterClassW(&cls);
    return CreateWindowExW(ex_style, name, name, WS_POPUP | WS_VISIBLE, x, y, w, h, 0, 0, 0, NULL);
}

/* Fill the left half of a layered window with one premultiplied colour, and the right half with another. */
static void update(HWND hwnd, int w, int h, DWORD left, DWORD right)
{
    BITMAPINFO info = {{sizeof(info.bmiHeader), w, -h, 1, 32, BI_RGB}};
    BLENDFUNCTION blend = {AC_SRC_OVER, 0, 255, AC_SRC_ALPHA};
    HDC hdc = CreateCompatibleDC(0);
    SIZE size = {w, h};
    POINT src = {0};
    HBITMAP bitmap;
    DWORD *bits;
    int i;

    bitmap = CreateDIBSection(hdc, &info, DIB_RGB_COLORS, (void **)&bits, NULL, 0);
    for (i = 0; i < w * h; i++) bits[i] = i % w < w / 2 ? left : right;
    SelectObject(hdc, bitmap);
    ok(UpdateLayeredWindow(hwnd, 0, NULL, &size, hdc, &src, 0, &blend, ULW_ALPHA), "UpdateLayeredWindow error %lu", GetLastError());
    DeleteDC(hdc);
    DeleteObject(bitmap);
}

/* Clicks go through transparent pixels, but not through nearly transparent ones. */
static void test_hit_test(void)
{
    HWND below = create(0, 100, 100, 200, 200, (HBRUSH)GetStockObject(WHITE_BRUSH));
    HWND above = create(WS_EX_LAYERED | WS_EX_TOPMOST, 100, 100, 200, 200, 0);
    POINT left = {150, 200}, right = {250, 200};

    update(above, 200, 200, 0x00000000, 0xff00ff00);
    pump(300);
    ok(WindowFromPoint(left) == below, "a transparent pixel takes the click");
    ok(WindowFromPoint(right) == above, "an opaque pixel doesn't take the click");

    update(above, 200, 200, 0x01000000, 0x00000000);
    pump(300);
    ok(WindowFromPoint(left) == above, "a pixel with alpha 1 doesn't take the click");
    ok(WindowFromPoint(right) == below, "the clickable area isn't updated");

    DestroyWindow(above);
    DestroyWindow(below);
}

static void check_pixel(int x, int y, COLORREF want, const char *what)
{
    HDC hdc = GetDC(0);
    COLORREF got = GetPixel(hdc, x, y);

    ReleaseDC(0, hdc);
    ok(got == want, "%s: colour %06lx, want %06lx", what, got, want);
}

/* A layered child window is drawn inside its parent, and its parent shows where it's transparent. */
static void test_layered_child(void)
{
    HWND parent = create(0, 400, 300, 200, 200, CreateSolidBrush(RGB(0, 0, 255)));
    HWND child = create(WS_EX_LAYERED | WS_EX_NOACTIVATE, 0, 0, 100, 50, 0);

    update(child, 100, 50, 0xffff0000, 0x01000000);
    SetWindowLongW(child, GWL_STYLE, WS_CHILD | WS_VISIBLE);
    SetParent(child, parent);
    SetWindowPos(child, HWND_TOP, 40, 60, 100, 50, SWP_NOACTIVATE);
    pump(300);
    update(child, 100, 50, 0xffff0000, 0x01000000);
    pump(300);

    check_pixel(410, 310, RGB(0, 0, 255), "parent");
    check_pixel(465, 385, RGB(255, 0, 0), "opaque half of the child");
    check_pixel(515, 385, RGB(0, 0, 255), "transparent half of the child");

    InvalidateRect(parent, NULL, TRUE);
    UpdateWindow(parent);
    pump(300);
    check_pixel(465, 385, RGB(255, 0, 0), "child after the parent was painted again");

    MoveWindow(parent, 420, 330, 200, 200, TRUE);
    pump(300);
    check_pixel(485, 415, RGB(255, 0, 0), "child after the parent moved");

    DestroyWindow(parent);
}

/* DirectWrite must know a Windows path for Wine's own fonts, or WPF can't use them. */
static void test_font_path(void)
{
    IDWriteLocalFontFileLoader *local = NULL;
    IDWriteFontCollection *collection;
    IDWriteFontFileLoader *loader;
    IDWriteFontFamily *family;
    IDWriteFactory *factory;
    IDWriteFontFace *face;
    IDWriteFontFile *file;
    IDWriteFont *font;
    UINT32 index, size, count = 1;
    WCHAR path[MAX_PATH] = L"";
    const void *key;
    BOOL found;

    DWriteCreateFactory(DWRITE_FACTORY_TYPE_ISOLATED, &IID_IDWriteFactory, (IUnknown **)&factory);
    IDWriteFactory_GetSystemFontCollection(factory, &collection, FALSE);
    IDWriteFontCollection_FindFamilyName(collection, L"Tahoma", &index, &found);
    ok(found, "Tahoma not found");
    if (!found) return;

    IDWriteFontCollection_GetFontFamily(collection, index, &family);
    IDWriteFontFamily_GetFont(family, 0, &font);
    IDWriteFont_CreateFontFace(font, &face);
    IDWriteFontFace_GetFiles(face, &count, &file);
    IDWriteFontFile_GetLoader(file, &loader);
    IDWriteFontFile_GetReferenceKey(file, &key, &size);
    IDWriteFontFileLoader_QueryInterface(loader, &IID_IDWriteLocalFontFileLoader, (void **)&local);
    if (local) IDWriteLocalFontFileLoader_GetFilePathFromKey(local, key, size, path, MAX_PATH);
    ok(path[0] && path[1] == ':', "Tahoma has the path \"%ls\"", path);
}

int main(void)
{
    test_hit_test();
    test_layered_child();
    test_font_path();
    printf("windows and fonts: %s\n", failures ? "FAILED" : "all passed");
    return failures != 0;
}
