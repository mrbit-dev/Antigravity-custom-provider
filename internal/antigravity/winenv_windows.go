//go:build windows

package antigravity

import (
	"syscall"
	"unsafe"
)

const (
	hkeyCurrentUser  = uintptr(0x80000001)
	hkeyLocalMachine = uintptr(0x80000002)

	keyQueryValue = 0x0001
	keySetValue   = 0x0002
	keyRead       = 0x20019

	regSZ       = 1
	regExpandSZ = 2

	errorFileNotFound = 2

	hwndBroadcast   = uintptr(0xffff)
	wmSettingChange = uintptr(0x001A)
	smtoAbortIfHung = uintptr(0x0002)

	hkcuEnvSubkey = `Environment`
	hklmEnvSubkey = `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`
)

var (
	advapi32                = syscall.NewLazyDLL("advapi32.dll")
	procRegOpenKeyExW       = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueExW    = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueExW      = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW     = advapi32.NewProc("RegDeleteValueW")
	procRegCloseKey         = advapi32.NewProc("RegCloseKey")
	user32                  = syscall.NewLazyDLL("user32.dll")
	procSendMessageTimeoutW = user32.NewProc("SendMessageTimeoutW")
)

type windowsEnvRegistry struct{}

func newOSRegistry() envRegistry { return windowsEnvRegistry{} }

func (windowsEnvRegistry) Supported() bool { return true }

func (windowsEnvRegistry) Get(name string) (string, bool, error) {
	return regReadString(hkeyCurrentUser, hkcuEnvSubkey, name)
}

func (windowsEnvRegistry) MachineHas(name string) bool {
	val, ok, err := regReadString(hkeyLocalMachine, hklmEnvSubkey, name)
	return err == nil && ok && val != ""
}

func (windowsEnvRegistry) Set(name, value string) error {
	subPtr, err := syscall.UTF16PtrFromString(hkcuEnvSubkey)
	if err != nil {
		return err
	}
	var hKey uintptr
	r0, _, _ := procRegOpenKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subPtr)), 0, keySetValue|keyQueryValue, uintptr(unsafe.Pointer(&hKey)))
	if r0 != 0 {
		return syscall.Errno(r0)
	}
	defer procRegCloseKey.Call(hKey)

	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	valUTF16, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	cbData := uintptr(len(valUTF16) * 2)
	r0, _, _ = procRegSetValueExW.Call(hKey, uintptr(unsafe.Pointer(namePtr)), 0, regSZ, uintptr(unsafe.Pointer(&valUTF16[0])), cbData)
	if r0 != 0 {
		return syscall.Errno(r0)
	}
	return nil
}

func (windowsEnvRegistry) Delete(name string) error {
	subPtr, err := syscall.UTF16PtrFromString(hkcuEnvSubkey)
	if err != nil {
		return err
	}
	var hKey uintptr
	r0, _, _ := procRegOpenKeyExW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(subPtr)), 0, keySetValue|keyQueryValue, uintptr(unsafe.Pointer(&hKey)))
	if r0 != 0 {
		if r0 == errorFileNotFound {
			return nil
		}
		return syscall.Errno(r0)
	}
	defer procRegCloseKey.Call(hKey)

	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	r0, _, _ = procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(namePtr)))
	if r0 != 0 && r0 != errorFileNotFound {
		return syscall.Errno(r0)
	}
	return nil
}

func (windowsEnvRegistry) Broadcast() error {
	envPtr, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return err
	}
	var result uintptr
	_, _, _ = procSendMessageTimeoutW.Call(
		hwndBroadcast,
		wmSettingChange,
		0,
		uintptr(unsafe.Pointer(envPtr)),
		smtoAbortIfHung,
		2000,
		uintptr(unsafe.Pointer(&result)),
	)
	return nil
}

func regReadString(root uintptr, subkey, name string) (string, bool, error) {
	subPtr, err := syscall.UTF16PtrFromString(subkey)
	if err != nil {
		return "", false, err
	}
	var hKey uintptr
	r0, _, _ := procRegOpenKeyExW.Call(root, uintptr(unsafe.Pointer(subPtr)), 0, keyRead, uintptr(unsafe.Pointer(&hKey)))
	if r0 != 0 {
		if r0 == errorFileNotFound {
			return "", false, nil
		}
		return "", false, syscall.Errno(r0)
	}
	defer procRegCloseKey.Call(hKey)

	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return "", false, err
	}
	var typ, cbData uint32
	r0, _, _ = procRegQueryValueExW.Call(hKey, uintptr(unsafe.Pointer(namePtr)), 0, uintptr(unsafe.Pointer(&typ)), 0, uintptr(unsafe.Pointer(&cbData)))
	if r0 != 0 {
		if r0 == errorFileNotFound {
			return "", false, nil
		}
		return "", false, syscall.Errno(r0)
	}
	if typ != regSZ && typ != regExpandSZ {
		return "", true, nil
	}
	if cbData == 0 {
		return "", true, nil
	}
	buf := make([]uint16, (cbData+1)/2+1)
	cbBuf := uint32(len(buf) * 2)
	r0, _, _ = procRegQueryValueExW.Call(hKey, uintptr(unsafe.Pointer(namePtr)), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&cbBuf)))
	if r0 != 0 {
		return "", false, syscall.Errno(r0)
	}
	return syscall.UTF16ToString(buf), true, nil
}
