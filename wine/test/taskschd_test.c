/*
 * Tests for the patched taskschd.dll. Runs inside a throwaway Wine prefix, see test.sh.
 * SPDX-License-Identifier: LGPL-2.1-or-later
 */
#define COBJMACROS
#include <initguid.h>
#include <windows.h>
#include <taskschd.h>
#include <stdio.h>

static int failures;
#define ok(cond, ...) do { if (!(cond)) { failures++; printf("FAIL line %d: ", __LINE__); printf(__VA_ARGS__); printf("\n"); } } while (0)
#define ok_hr(expr) do { HRESULT hr_ = (expr); ok(hr_ == S_OK, "%s = %08lx", #expr, (long)hr_); } while (0)

static BOOL same(BSTR got, const WCHAR *want)
{
    BOOL ret = got && !lstrcmpW(got, want);
    if (!ret) printf("got \"%ls\", want \"%ls\"\n", got ? got : L"(null)", want);
    SysFreeString(got);
    return ret;
}

static void add_exec(IActionCollection *actions, const WCHAR *path, const WCHAR *args)
{
    BSTR bpath = path ? SysAllocString(path) : NULL, bargs = SysAllocString(args);
    IAction *action = NULL;

    ok_hr(IActionCollection_Create(actions, TASK_ACTION_EXEC, &action));
    if (action)
    {
        if (bpath) ok_hr(IExecAction_put_Path((IExecAction *)action, bpath));
        ok_hr(IExecAction_put_Arguments((IExecAction *)action, bargs));
        IAction_Release(action);
    }
    SysFreeString(bpath);
    SysFreeString(bargs);
}

/* Releasing a definition must release every action exactly once. */
static void test_release(ITaskService *service)
{
    int n, i;

    for (n = 0; n <= 9; n++)
    {
        ITaskDefinition *def;
        IActionCollection *actions;
        IAction *kept = NULL;
        LONG count = -1;

        ok_hr(ITaskService_NewTask(service, 0, &def));
        ok_hr(ITaskDefinition_get_Actions(def, &actions));
        for (i = 0; i < n; i++) add_exec(actions, L"C:\\a.exe", L"");
        ok_hr(IActionCollection_get_Count(actions, &count));
        ok(count == n, "count = %ld, want %d", (long)count, n);
        ok(IActionCollection_get_Item(actions, 0, &kept) == E_INVALIDARG, "item 0 was accepted");
        ok(IActionCollection_get_Item(actions, n + 1, &kept) == E_INVALIDARG, "item past the end was accepted");
        if (n) ok_hr(IActionCollection_get_Item(actions, 1, &kept));
        IActionCollection_Release(actions);
        ok(!ITaskDefinition_Release(def), "definition leaked");
        if (kept) ok(!IAction_Release(kept), "action has the wrong reference count");
    }
}

static void test_register_and_run(ITaskService *service)
{
    BSTR root = SysAllocString(L"\\"), name = SysAllocString(L"schrodinger-test"), user = SysAllocString(L"S-1-5-32-545"), str;
    WCHAR marker[] = L"C:\\taskschd-test-marker";
    ITaskDefinition *def, *loaded;
    IActionCollection *actions;
    IIdleSettings *idle;
    ITaskSettings *settings;
    IPrincipal *principal;
    IRegisteredTask *task = NULL;
    IRunningTask *running = NULL;
    ITaskFolder *folder;
    IAction *action = NULL;
    VARIANT empty;
    VARIANT_BOOL stop = VARIANT_TRUE;
    LONG count = 0;
    int i;

    VariantInit(&empty);
    DeleteFileW(marker);
    ok_hr(ITaskService_GetFolder(service, root, &folder));
    ITaskFolder_DeleteTask(folder, name, 0);
    ok_hr(ITaskService_NewTask(service, 0, &def));

    ok_hr(ITaskDefinition_get_Principal(def, &principal));
    ok_hr(IPrincipal_put_GroupId(principal, user));
    ok_hr(IPrincipal_put_LogonType(principal, TASK_LOGON_GROUP));
    ok_hr(IPrincipal_get_GroupId(principal, &str));
    ok(same(str, L"S-1-5-32-545"), "group id");
    IPrincipal_Release(principal);

    ok_hr(ITaskDefinition_get_Settings(def, &settings));
    ok_hr(ITaskSettings_get_IdleSettings(settings, &idle));
    ok_hr(IIdleSettings_put_StopOnIdleEnd(idle, VARIANT_FALSE));
    IIdleSettings_Release(idle);
    ok_hr(ITaskSettings_get_IdleSettings(settings, &idle));
    ok_hr(IIdleSettings_get_StopOnIdleEnd(idle, &stop));
    ok(stop == VARIANT_FALSE, "idle settings were not kept");
    IIdleSettings_Release(idle);
    ITaskSettings_Release(settings);

    /* & and > must survive being saved as XML */
    ok_hr(ITaskDefinition_get_Actions(def, &actions));
    add_exec(actions, L"%SystemRoot%\\system32\\cmd.exe", L"/c echo a&echo b> C:\\taskschd-test-marker");
    IActionCollection_Release(actions);

    ok_hr(ITaskFolder_RegisterTaskDefinition(folder, name, def, TASK_CREATE_OR_UPDATE, empty, empty,
                                             TASK_LOGON_GROUP, empty, &task));
    if (task) IRegisteredTask_Release(task);
    ITaskDefinition_Release(def);
    task = NULL;

    ok_hr(ITaskFolder_GetTask(folder, name, &task));
    if (!task) goto done;
    ok_hr(IRegisteredTask_get_Definition(task, &loaded));
    ok_hr(ITaskDefinition_get_Actions(loaded, &actions));
    ok_hr(IActionCollection_get_Count(actions, &count));
    ok(count == 1, "loaded %ld actions, want 1", (long)count);
    ok_hr(IActionCollection_get_Item(actions, 1, &action));
    if (action)
    {
        ok_hr(IExecAction_get_Path((IExecAction *)action, &str));
        ok(same(str, L"%SystemRoot%\\system32\\cmd.exe"), "path");
        ok_hr(IExecAction_get_Arguments((IExecAction *)action, &str));
        ok(same(str, L"/c echo a&echo b> C:\\taskschd-test-marker"), "arguments");
        IAction_Release(action);
    }
    IActionCollection_Release(actions);
    ITaskDefinition_Release(loaded);

    ok_hr(IRegisteredTask_Run(task, empty, &running));
    ok(!!running, "no running task was returned");
    if (running)
    {
        DWORD pid = 0;
        ok_hr(IRunningTask_get_EnginePID(running, &pid));
        ok(pid, "no process id");
        ok(!IRunningTask_Release(running), "running task leaked");
    }
    for (i = 0; i < 100 && GetFileAttributesW(marker) == INVALID_FILE_ATTRIBUTES; i++) Sleep(100);
    ok(GetFileAttributesW(marker) != INVALID_FILE_ATTRIBUTES, "the task did not run");
    DeleteFileW(marker);
    IRegisteredTask_Release(task);
    ok_hr(ITaskFolder_DeleteTask(folder, name, 0));

done:
    ITaskFolder_Release(folder);
    SysFreeString(root);
    SysFreeString(name);
    SysFreeString(user);
}

int main(void)
{
    ITaskService *service;
    VARIANT empty;

    VariantInit(&empty);
    ok_hr(CoInitializeEx(NULL, COINIT_APARTMENTTHREADED));
    ok_hr(CoCreateInstance(&CLSID_TaskScheduler, NULL, CLSCTX_INPROC_SERVER, &IID_ITaskService, (void **)&service));
    ok_hr(ITaskService_Connect(service, empty, empty, empty, empty));
    printf("release\n"); fflush(stdout);
    test_release(service);
    printf("register and run\n"); fflush(stdout);
    test_register_and_run(service);
    ITaskService_Release(service);
    CoUninitialize();
    printf("%d-bit: %s\n", (int)sizeof(void *) * 8, failures ? "FAILED" : "all passed");
    return failures != 0;
}
