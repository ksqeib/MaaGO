# MaaCore runtime

This directory holds the MaaCore SDK binaries only. Resource data lives in the
sibling `base/resource/` tree, so core updates and resource updates are
independent:

```
core/                          # ksqeib/MaaCore SDK
├── MaaCore.dll
├── MaaUtils.dll
├── DirectML.dll
├── fastdeploy_ppocr_maa.dll
├── onnxruntime_maa.dll
├── opencv_world4_maa.dll
├── MaaAdbControlUnit.dll            # from the official MAA package
├── MaaWin32ControlUnit.dll          # MaaGO RDP bridge (or official when not installed)
├── MaaWin32ControlUnit.official.dll # original DLL used by local Win32 mode
├── deps.json                        # runtime DLL manifest (SDK archive root)
├── .maago-core-version
└── adb/
    ├── adb.exe
    ├── AdbWinApi.dll
    └── AdbWinUsbApi.dll

base/                          # official MAA package
├── MaaCore.dll                # official core, selectable in the settings
├── MaaUtils.dll
├── .maago-base-version
└── resource/                  # shared by both cores
    ├── version.json
    ├── tasks/
    ├── template/
    └── ...
```

`MaaCore.dll` and the runtime DLLs are large binaries and are ignored by git.
MaaGO downloads them on first start (the nightly release only contains
`MaaGO.exe`): the official MAA package goes to `base/`, the MaaCore SDK with its
runtime bundle goes to `core/`, and ADB comes from Android platform-tools.

The SDK archive keeps the DLLs in `bin/` and puts `deps.json` at the archive
root; `scripts/install-core.ps1` handles both layouts. To recreate `core/`
from a local SDK package:

```powershell
powershell -ExecutionPolicy Bypass -File ..\scripts\install-core.ps1 `
  -Source "D:\tool\MaaCore-sdk" `
  -AdbSource "D:\tool\platform-tools" `
  -Version "nightly"
```

After a manual core update, rerun `scripts/install-rdp-controlunit.ps1` if RDP
mode reports a missing or non-bridge `MaaWin32ControlUnit.dll`. The installer
keeps the official DLL as `MaaWin32ControlUnit.official.dll`, so local Win32
mode continues to work through the bridge's fallback. MaaGO does this
automatically when it installs a core.

The launcher looks for `core/` in this order:

1. `%MAAGO_CORE_DIR%`
2. `<exe dir>\core`
3. `<exe dir>\..\core`
4. `<working dir>\core`

MaaCore is loaded with `LOAD_WITH_ALTERED_SEARCH_PATH`, so its sibling DLLs are
resolved from this directory. `AsstLoadResource` is pointed at `base/`, not at
`core/`.

## Updating

```powershell
# Rebuild core from a local SDK package (does not touch base/resource/)
..\scripts\install-core.ps1 -Source "D:\tool\MaaCore-sdk" -Version "nightly"

# Download the latest SDK release (does not touch base/resource/)
..\scripts\update-core.ps1 -Version nightly

# Merge MaaResource hot-update data into base/resource/
..\scripts\update-resource.ps1
```

Proxy and mirror parameters are documented in
[../docs/proxy.zh-CN.md](../docs/proxy.zh-CN.md). The full manifest is in
[../docs/core-runtime.zh-CN.md](../docs/core-runtime.zh-CN.md).
