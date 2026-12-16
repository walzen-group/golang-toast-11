//go:build windows

package toast

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// WinRT interface IDs from the Windows Runtime metadata.
var (
	iidIActivationFactory = winrtGUID{
		0x00000035, 0x0000, 0x0000,
		[8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidIToastNotificationManagerStatics = winrtGUID{
		0x50ac103f, 0xd235, 0x4598,
		[8]byte{0xbb, 0xef, 0x98, 0xfe, 0x4d, 0x1a, 0x3a, 0xd4},
	}
	iidIToastNotificationFactory = winrtGUID{
		0x04124b20, 0x82c6, 0x4229,
		[8]byte{0xb1, 0x09, 0xfd, 0x9e, 0xd4, 0x66, 0x2b, 0x53},
	}
	iidIXmlDocument = winrtGUID{
		0xf7f3a506, 0x1e87, 0x42d6,
		[8]byte{0xbc, 0xfb, 0xb8, 0xc8, 0x09, 0xfa, 0x54, 0x94},
	}
	iidIXmlDocumentIO = winrtGUID{
		0x6cd0e74e, 0xee65, 0x4489,
		[8]byte{0x9e, 0xbf, 0xca, 0x43, 0xe8, 0x7b, 0xa6, 0x37},
	}
)

const (
	roInitMultithreaded = 1
	sOK                 = 0
	sFalse              = 1
	rpcEChangedMode     = 0x80010106

	// IUnknown occupies vtable slots 0-2 and IInspectable slots 3-5.
	firstInterfaceMethod = 6
)

var (
	combase                    = syscall.NewLazyDLL("combase.dll")
	procRoInitialize           = combase.NewProc("RoInitialize")
	procRoUninitialize         = combase.NewProc("RoUninitialize")
	procRoGetActivationFactory = combase.NewProc("RoGetActivationFactory")
	procWindowsCreateString    = combase.NewProc("WindowsCreateString")
	procWindowsDeleteString    = combase.NewProc("WindowsDeleteString")
)

type winrtGUID struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

type comPtr struct {
	raw unsafe.Pointer
}

func (p comPtr) vtableMethod(index int) uintptr {
	vtable := *(*unsafe.Pointer)(p.raw)
	slot := unsafe.Add(vtable, uintptr(index)*unsafe.Sizeof(uintptr(0)))
	return *(*uintptr)(slot)
}

func (p comPtr) queryInterface(iid *winrtGUID) (comPtr, error) {
	var out unsafe.Pointer
	r1, _, _ := syscall.SyscallN(
		p.vtableMethod(0),
		uintptr(p.raw),
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&out)),
	)
	runtime.KeepAlive(iid)
	runtime.KeepAlive(out)
	if hresultFailed(r1) {
		return comPtr{}, hresultError("IUnknown.QueryInterface", r1)
	}
	return comPtr{out}, nil
}

func (p comPtr) release() {
	if p.raw == nil {
		return
	}
	_, _, _ = syscall.SyscallN(p.vtableMethod(2), uintptr(p.raw))
}

func hresultFailed(r uintptr) bool {
	return int32(uint32(r)) < 0
}

func hresultError(operation string, r uintptr) error {
	return fmt.Errorf("toast: %s failed with HRESULT 0x%08X", operation, uint32(r))
}

func createHString(s string) (uintptr, error) {
	utf16, err := syscall.UTF16FromString(s)
	if err != nil {
		return 0, fmt.Errorf("toast: encode string as UTF-16: %w", err)
	}
	var hstring uintptr
	r1, _, _ := syscall.SyscallN(
		procWindowsCreateString.Addr(),
		uintptr(unsafe.Pointer(&utf16[0])),
		uintptr(len(utf16)-1),
		uintptr(unsafe.Pointer(&hstring)),
	)
	runtime.KeepAlive(utf16)
	runtime.KeepAlive(hstring)
	if hresultFailed(r1) {
		return 0, hresultError("WindowsCreateString", r1)
	}
	return hstring, nil
}

func roGetActivationFactory(classID uintptr, iid *winrtGUID) (comPtr, error) {
	var factory unsafe.Pointer
	r1, _, _ := syscall.SyscallN(
		procRoGetActivationFactory.Addr(),
		classID,
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&factory)),
	)
	runtime.KeepAlive(iid)
	runtime.KeepAlive(factory)
	if hresultFailed(r1) {
		return comPtr{}, hresultError("RoGetActivationFactory", r1)
	}
	return comPtr{factory}, nil
}

func activateXmlDocument(classID uintptr) (comPtr, error) {
	factory, err := roGetActivationFactory(classID, &iidIActivationFactory)
	if err != nil {
		return comPtr{}, err
	}
	defer factory.release()

	var instance unsafe.Pointer
	r1, _, _ := syscall.SyscallN(
		factory.vtableMethod(firstInterfaceMethod),
		uintptr(factory.raw),
		uintptr(unsafe.Pointer(&instance)),
	)
	runtime.KeepAlive(instance)
	if hresultFailed(r1) {
		return comPtr{}, hresultError("IActivationFactory.ActivateInstance", r1)
	}
	return comPtr{instance}, nil
}

func loadXml(xmlIO comPtr, xmlHString uintptr) error {
	r1, _, _ := syscall.SyscallN(
		xmlIO.vtableMethod(firstInterfaceMethod),
		uintptr(xmlIO.raw),
		xmlHString,
	)
	if hresultFailed(r1) {
		return hresultError("IXmlDocumentIO.LoadXml", r1)
	}
	return nil
}

func createToastNotification(factory, content comPtr) (comPtr, error) {
	var notification unsafe.Pointer
	r1, _, _ := syscall.SyscallN(
		factory.vtableMethod(firstInterfaceMethod),
		uintptr(factory.raw),
		uintptr(content.raw),
		uintptr(unsafe.Pointer(&notification)),
	)
	runtime.KeepAlive(notification)
	if hresultFailed(r1) {
		return comPtr{}, hresultError("IToastNotificationFactory.CreateToastNotification", r1)
	}
	return comPtr{notification}, nil
}

func createToastNotifier(statics comPtr, appID uintptr) (comPtr, error) {
	// IToastNotificationManagerStatics methods after IInspectable:
	// 0 CreateToastNotifier, 1 CreateToastNotifierWithId.
	const createToastNotifierWithId = firstInterfaceMethod + 1

	var notifier unsafe.Pointer
	r1, _, _ := syscall.SyscallN(
		statics.vtableMethod(createToastNotifierWithId),
		uintptr(statics.raw),
		appID,
		uintptr(unsafe.Pointer(&notifier)),
	)
	runtime.KeepAlive(notifier)
	if hresultFailed(r1) {
		return comPtr{}, hresultError("IToastNotificationManagerStatics.CreateToastNotifierWithId", r1)
	}
	return comPtr{notifier}, nil
}

func showNotification(notifier, notification comPtr) error {
	// IToastNotifier methods after IInspectable: 0 Show, 1 Hide, 2 Setting, ...
	r1, _, _ := syscall.SyscallN(
		notifier.vtableMethod(firstInterfaceMethod),
		uintptr(notifier.raw),
		uintptr(notification.raw),
	)
	if hresultFailed(r1) {
		return hresultError("IToastNotifier.Show", r1)
	}
	return nil
}

func showToast(appID, xml string) error {
	if appID == "" {
		appID = "Windows App"
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	r1, _, _ := syscall.SyscallN(procRoInitialize.Addr(), uintptr(roInitMultithreaded))
	hr := uint32(r1)
	if hresultFailed(r1) && hr != rpcEChangedMode {
		return hresultError("RoInitialize", r1)
	}
	if hr == sOK || hr == sFalse {
		defer func() {
			_, _, _ = syscall.SyscallN(procRoUninitialize.Addr())
		}()
	}

	// Delete every HSTRING on every exit path. They stay alive until all
	// WinRT calls that use them have returned.
	var hstrings []uintptr
	defer func() {
		for i := len(hstrings) - 1; i >= 0; i-- {
			_, _, _ = syscall.SyscallN(procWindowsDeleteString.Addr(), hstrings[i])
		}
	}()
	newString := func(s string) (uintptr, error) {
		h, err := createHString(s)
		if err != nil {
			return 0, err
		}
		hstrings = append(hstrings, h)
		return h, nil
	}

	// Release every COM interface pointer on every exit path, including
	// partially constructed chains.
	var interfaces []comPtr
	defer func() {
		for i := len(interfaces) - 1; i >= 0; i-- {
			interfaces[i].release()
		}
	}()
	track := func(p comPtr) comPtr {
		if p.raw != nil {
			interfaces = append(interfaces, p)
		}
		return p
	}

	managerClass, err := newString("Windows.UI.Notifications.ToastNotificationManager")
	if err != nil {
		return err
	}
	toastClass, err := newString("Windows.UI.Notifications.ToastNotification")
	if err != nil {
		return err
	}
	xmlClass, err := newString("Windows.Data.Xml.Dom.XmlDocument")
	if err != nil {
		return err
	}
	appIDHString, err := newString(appID)
	if err != nil {
		return err
	}
	xmlHString, err := newString(xml)
	if err != nil {
		return err
	}

	document, err := activateXmlDocument(xmlClass)
	if err != nil {
		return err
	}
	track(document)
	xmlIO, err := document.queryInterface(&iidIXmlDocumentIO)
	if err != nil {
		return err
	}
	track(xmlIO)
	if err := loadXml(xmlIO, xmlHString); err != nil {
		return err
	}
	xmlContent, err := document.queryInterface(&iidIXmlDocument)
	if err != nil {
		return err
	}
	track(xmlContent)

	managerStatics, err := roGetActivationFactory(managerClass, &iidIToastNotificationManagerStatics)
	if err != nil {
		return err
	}
	track(managerStatics)
	toastFactory, err := roGetActivationFactory(toastClass, &iidIToastNotificationFactory)
	if err != nil {
		return err
	}
	track(toastFactory)

	toastNotification, err := createToastNotification(toastFactory, xmlContent)
	if err != nil {
		return err
	}
	track(toastNotification)
	notifier, err := createToastNotifier(managerStatics, appIDHString)
	if err != nil {
		return err
	}
	track(notifier)

	return showNotification(notifier, toastNotification)
}
