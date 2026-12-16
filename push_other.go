//go:build !windows

package toast

import "errors"

func showToast(appID, xml string) error {
	return errors.New("toast: notifications are only supported on Windows")
}
