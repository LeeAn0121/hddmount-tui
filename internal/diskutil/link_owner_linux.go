package diskutil

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

// applyLinkOwner는 sudo 실행 계정과 기본 그룹을 두 웹 링크에 적용한다.
// sudo 정보가 없으면 기존 소유권을 유지한다. 조회 및 변경 오류를 반환한다.
func applyLinkOwner(paths []string) error {
	uid := os.Getenv("SUDO_UID")

	if uid == "" || uid == "0" || os.Geteuid() != 0 {
		return nil
	}

	account, err := user.LookupId(uid)

	if err != nil {
		return err
	}

	owner, err := strconv.ParseUint(account.Uid, 10, 32)

	if err != nil {
		return err
	}

	group, err := strconv.ParseUint(account.Gid, 10, 32)

	if err != nil {
		return err
	}

	return setLinkOwners(paths, int(owner), int(group))
}

// setLinkOwners는 지정한 링크 자체에만 uid와 gid를 적용한다.
//
// paths는 확인된 업로드 링크 목록이다. 성공하면 nil을 반환한다.
// 경로 검사나 변경이 실패하면 앞서 변경한 소유권을 복구하고 오류를 반환한다.
func setLinkOwners(paths []string, uid, gid int) (err error) {
	for _, path := range paths {
		var info syscall.Stat_t

		if err := syscall.Lstat(path, &info); err != nil {
			return err
		}

		if info.Mode&syscall.S_IFMT != syscall.S_IFLNK {
			return fmt.Errorf("업로드 링크가 변경되었습니다: %s", path)
		}

		if int(info.Uid) == uid && int(info.Gid) == gid {
			continue
		}

		if err := os.Lchown(path, uid, gid); err != nil {
			return err
		}

		defer func(link string, original syscall.Stat_t) {
			if err == nil {
				return
			}

			var current syscall.Stat_t

			if checkErr := syscall.Lstat(link, &current); checkErr != nil {
				err = errors.Join(err, checkErr)
				return
			}

			if current.Dev != original.Dev || current.Ino != original.Ino {
				err = errors.Join(err, fmt.Errorf("소유권 복구 중 링크가 변경되었습니다: %s", link))
				return
			}

			err = errors.Join(err, os.Lchown(link, int(original.Uid), int(original.Gid)))
		}(path, info)
	}

	return nil
}
