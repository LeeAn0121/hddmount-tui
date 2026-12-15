package diskutil

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestLinkOwnerRollback은 두 번째 경로 오류 시 첫 링크와 대상의 소유권을 검사한다.
// root 권한이 없는 환경에서는 소유권 변경 검사를 생략한다.
func TestLinkOwnerRollback(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("root 권한 필요")
	}

	root := t.TempDir()
	link := filepath.Join(root, "uploads")
	target := t.TempDir()
	requireSymlink(t, target, link)

	if err := setLinkOwners([]string{link, target}, 12345, 12345); err == nil {
		t.Fatal("일반 디렉터리를 링크로 처리함")
	}

	for _, path := range []string{link, target} {
		var info syscall.Stat_t

		if err := syscall.Lstat(path, &info); err != nil {
			t.Fatal(err)
		}

		if info.Uid != 0 || int(info.Gid) != os.Getegid() {
			t.Fatalf("%s 소유권 변경: %d:%d", path, info.Uid, info.Gid)
		}
	}
}
