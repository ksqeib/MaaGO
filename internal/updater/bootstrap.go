package updater

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	"MaaGO/internal/config"
)

// The nightly release ships only MaaGO.exe. Everything the launcher needs at
// runtime is fetched here, on demand:
//
//   - the official MAA base package (resource tree + official core + control
//     units) from MaaAssistantArknights,
//   - the custom MaaCore SDK and its runtime DLLs from ksqeib/MaaCoreBuild,
//   - ADB from Google's platform-tools,
//   - MaaGO's own RDP control unit, which cannot come from upstream.
const (
	controlUnitURL = "https://github.com/ksqeib/MaaGO/releases/download/nightly/MaaWin32ControlUnit.dll"
	adbToolsURL    = "https://dl.google.com/android/repository/platform-tools-latest-windows.zip"
	adbToolFiles   = "adb.exe,AdbWinApi.dll,AdbWinUsbApi.dll"
)

func coreInstalled(coreDir string) bool {
	info, err := os.Stat(filepath.Join(coreDir, "MaaCore.dll"))
	return err == nil && !info.IsDir()
}

// Bootstrap prepares a fresh install: when core/ or base/ is missing it
// downloads the official base package, the custom MaaCore SDK (including the
// runtime DLLs) and then ADB and the RDP control unit. It installs everything
// directly instead of staging it, because no MaaCore is loaded in the process
// that runs the bootstrap; a restart is only needed to load the new core.
//
// It reports whether anything was installed or repaired.
func (s *Service) Bootstrap(ctx context.Context) (bool, error) {
	if s == nil {
		return false, nil
	}
	s.mu.Lock()
	if s.bootstrapping {
		s.mu.Unlock()
		return false, nil
	}
	s.bootstrapping = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.bootstrapping = false
		s.mu.Unlock()
	}()

	cfg, err := config.Load()
	if err != nil {
		s.fail(err)
		return false, err
	}

	needBase := !s.baseInstalled()
	needCore := !coreInstalled(s.coreDir)
	if !needBase && !needCore {
		// A complete install: only make sure the add-ons that never shipped in
		// the repository are present.
		return s.installAddons(ctx, cfg)
	}

	if needBase {
		s.setTarget("resource-base")
		s.setStatus(Status{
			Stage:   StageDownload,
			Message: "正在下载官方 MAA 底包和资源",
		})
		if err := s.DownloadBase(ctx); err != nil {
			s.fail(err)
			return false, err
		}
		if message, err := ApplyPending(s.coreDir); err != nil {
			s.fail(err)
			return false, err
		} else {
			s.notice(message)
		}
		// A core installed before the base package has no control units yet.
		if coreInstalled(s.coreDir) {
			if err := s.copyCompanionCoreFiles(s.coreDir); err != nil {
				s.notice(fmt.Sprintf("控制单元复制失败：%v", err))
			}
		}
	}

	if needCore {
		s.setTarget("core")
		s.setStatus(Status{
			Stage:   StageDownload,
			Message: "正在下载 MaaCore 和运行库",
		})
		if err := s.DownloadCore(ctx, ""); err != nil {
			s.fail(err)
			return false, err
		}
		if message, err := ApplyPending(s.coreDir); err != nil {
			s.fail(err)
			return false, err
		} else {
			s.notice(message)
		}
	}

	addons, _ := s.installAddons(ctx, cfg)

	s.setTarget("core")
	s.setStatus(Status{
		Stage:        StageReady,
		Message:      "运行环境已就绪，重启 MaaGO 后加载",
		Progress:     100,
		NeedsRestart: true,
	})
	return needBase || needCore || addons, nil
}

// installAddons installs the pieces that have no upstream MaaGO equivalent.
// Failures are reported but never block the app: a missing ADB can be supplied
// in the settings, and a missing RDP control unit only affects RDP mode.
func (s *Service) installAddons(ctx context.Context, cfg config.AppConfig) (bool, error) {
	installed := false
	if changed, err := s.ensureControlUnit(ctx, cfg); err != nil {
		s.notice(fmt.Sprintf("RDP 控制单元安装失败：%v", err))
	} else if changed {
		installed = true
	}
	if changed, err := s.ensureADB(ctx, cfg); err != nil {
		s.notice(fmt.Sprintf("ADB 安装失败：%v", err))
	} else if changed {
		installed = true
	}
	return installed, nil
}

// notice records a bootstrap message in the application log. Progress that the
// UI needs travels through the regular update status events instead.
func (s *Service) notice(message string) {
	if strings.TrimSpace(message) == "" {
		return
	}
	log.Printf("updater: %s", message)
}

// ensureControlUnit installs MaaGO's RDP control unit next to MaaCore.dll and
// keeps the official one as MaaWin32ControlUnit.official.dll. Local Win32 mode
// forwards to the official DLL.
func (s *Service) ensureControlUnit(ctx context.Context, cfg config.AppConfig) (bool, error) {
	target := filepath.Join(s.coreDir, "MaaWin32ControlUnit.dll")
	official := filepath.Join(s.coreDir, "MaaWin32ControlUnit.official.dll")
	targetExists := fileExists(target)
	officialExists := fileExists(official)
	if targetExists && officialExists {
		// The pair is already installed.
		return false, nil
	}

	client, err := httpClient(cfg, "")
	if err != nil {
		return false, err
	}
	stage := filepath.Join(s.updates, "controlunit")
	if err := os.MkdirAll(stage, 0o755); err != nil {
		return false, err
	}
	download := filepath.Join(stage, "MaaWin32ControlUnit.dll")
	s.setStatus(Status{Stage: StageDownload, Message: "downloading RDP control unit"})
	if err := s.download(ctx, client, withMirror(controlUnitURL, cfg.Update.Mirror), download, "rdp-control-unit", 0); err != nil {
		_ = os.RemoveAll(stage)
		return false, err
	}
	if err := verifyPE(download); err != nil {
		_ = os.RemoveAll(stage)
		return false, err
	}
	if targetExists && !officialExists {
		if err := copyFile(target, official); err != nil {
			_ = os.RemoveAll(stage)
			return false, err
		}
	}
	if err := copyFile(download, target); err != nil {
		_ = os.RemoveAll(stage)
		return false, err
	}
	_ = os.RemoveAll(stage)
	return true, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// ensureADB installs adb.exe and its two helper DLLs under core/adb.
func (s *Service) ensureADB(ctx context.Context, cfg config.AppConfig) (bool, error) {
	if _, err := os.Stat(filepath.Join(s.coreDir, "adb", "adb.exe")); err == nil {
		return false, nil
	}
	client, err := httpClient(cfg, "")
	if err != nil {
		return false, err
	}
	stage := filepath.Join(s.updates, "adb")
	if err := os.MkdirAll(stage, 0o755); err != nil {
		return false, err
	}
	archive := filepath.Join(stage, "platform-tools.zip")
	s.setStatus(Status{Stage: StageDownload, Message: "downloading Android platform-tools"})
	if err := s.download(ctx, client, withMirror(adbToolsURL, cfg.Update.Mirror), archive, "platform-tools", 0); err != nil {
		_ = os.RemoveAll(stage)
		return false, err
	}
	if err := extractADBTools(archive, filepath.Join(s.coreDir, "adb")); err != nil {
		_ = os.RemoveAll(stage)
		return false, err
	}
	_ = os.RemoveAll(stage)
	return true, nil
}

// extractADBTools copies adb.exe and its helper DLLs out of a platform-tools
// archive, ignoring the rest of the package.
func extractADBTools(archive, destination string) error {
	wanted := strings.Split(adbToolFiles, ",")
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	found := 0
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		name := path.Base(strings.ReplaceAll(entry.Name, "\\", "/"))
		keep := false
		for _, candidate := range wanted {
			if strings.EqualFold(name, candidate) {
				keep = true
				break
			}
		}
		if !keep {
			continue
		}
		if err := extractEntry(entry, destination, name); err != nil {
			return err
		}
		found++
	}
	if found < len(wanted) {
		return fmt.Errorf("platform-tools archive is missing files (found %d of %d)", found, len(wanted))
	}
	return nil
}

// verifyPE rejects truncated or non-Windows binaries before they are installed.
func verifyPE(file string) error {
	handle, err := os.Open(file)
	if err != nil {
		return err
	}
	defer handle.Close()
	header := make([]byte, 2)
	if _, err := io.ReadFull(handle, header); err != nil {
		return err
	}
	if string(header) != "MZ" {
		return errors.New("downloaded RDP control unit is not a Windows DLL")
	}
	return nil
}
