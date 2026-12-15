//go:build !linux

package diskutil

// applyLinkOwner는 Linux 외의 환경에서 링크 소유권을 유지하고 nil을 반환한다.
func applyLinkOwner(paths []string) error {
	return nil
}
