/*
 * .NET programs end at startup if icuuc.dll can't pass this call on to icu.dll. UiPath's update
 * service is one of them, and UiPath's installer undoes everything when it doesn't start.
 * SPDX-License-Identifier: LGPL-2.1-or-later
 */
#include <windows.h>
#include <stdio.h>

int main(void)
{
    void (__cdecl *chars_to_uchars)(const char *, WCHAR *, int);
    HMODULE icuuc = LoadLibraryW(L"icuuc.dll");
    WCHAR buffer[4] = {0};

    chars_to_uchars = (void *)GetProcAddress(icuuc, "u_charsToUChars");
    if (!chars_to_uchars)
    {
        printf("FAIL: u_charsToUChars is missing, was icu.dll built?\n");
        return 1;
    }
    chars_to_uchars("abc", buffer, 4);
    if (lstrcmpW(buffer, L"abc"))
    {
        printf("FAIL: u_charsToUChars returned the wrong text\n");
        return 1;
    }
    printf("icu (%d-bit): all passed\n", (int)sizeof(void *) * 8);
    return 0;
}
