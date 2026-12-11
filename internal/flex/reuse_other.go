//go:build darwin || linux

package flex

import "syscall"

// reuseAddr lets discovery share UDP 4992 with another client on the same
// computer. SliceTCI ships for Windows. This version lets the package build
// and its tests run on macOS and Linux, where a shared UDP port also needs
// SO_REUSEPORT.
func reuseAddr(_, _ string, c syscall.RawConn) error {
	var serr error
	err := c.Control(func(fd uintptr) {
		serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
		if serr == nil {
			serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEPORT, 1)
		}
	})
	if err != nil {
		return err
	}
	return serr
}
