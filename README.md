# hddmount-tui

Ubuntu 22.04 / 24.04 / 26.04 이상에서 1TB/2TB/4TB/8TB HDD를 안전하게 마운트하기 위한
Go + [Bubbletea](https://github.com/charmbracelet/bubbletea) 기반 TUI 도구입니다.
인터랙티브 TUI뿐 아니라 스크립트/자동화에 바로 꽂을 수 있는 CLI 서브커맨드도 제공합니다.

정적 바이너리(CGO_ENABLED=0)로 빌드되므로 **사용자 서버에 Go/Python 등 별도 런타임이
전혀 필요 없습니다.** `apt install hddmount-tui` 한 줄이면 끝입니다.

프로젝트 홈페이지: https://LeeAn0121.github.io/hddmount-tui

현재 릴리스: [v0.3.10](https://github.com/LeeAn0121/hddmount-tui/releases/tag/v0.3.10).
v0.3.10은 두 웹 업로드 링크에 sudo 실행 계정과 기본 그룹을 적용한다.
v0.3.9는 HDD 없이 시스템 디스크에 폴더와 업로드 링크를 준비하는 명시적 모드를 포함한다.
v0.3.8부터 Ubuntu 버전별 패키지 검사와 최신 util-linux의 fstab 검증을 포함한다.
v0.3.7부터 두 CMS 업로드 경로 수정과 `link-uploads` 명령을 설치 패키지에 포함한다.
기존 v0.3.6 패키지에는 이 수정이 없다.

## 주요 기능

- 시스템 루트 디스크를 자동으로 제외하고, 나머지 디스크를 1TB/2TB/4TB/8TB로 자동 분류
- 기존 파티션이 있으면 절대 자동으로 밀지 않고, "그대로 마운트" vs "전체 재포맷"을 직접 선택
- 포맷처럼 데이터가 삭제되는 작업은 장치/파티션 경로를 다시 타이핑해야 진행되는 이중 확인
- `/` 자체와 `/etc`, `/boot` 등 시스템 핵심 경로는 마운트 포인트로 지정 불가
- `/data`처럼 운영용으로 나눈 최상위 데이터 경로는 마운트 포인트로 지정 가능
- fstab 등록 시 자동 백업 + `findmnt --verify` 검사 + 실패 시 원본 복구
- 디스크 목록에서 SMART 상태를 바로 확인(`s`), 상세 리포트(`smartctl -a`) 조회 가능
- 마운트된 파티션을 마운트 위저드 없이 바로 해제(`u`)
- 마운트 시 마운트 포인트 이름을 딴 ext4 라벨 자동 설정
- CMS 업로드 경로 두 곳을 모두 `/data/uploads`로 연결한다. 기본 `link-uploads`는 `/data` 미마운트 시 중단한다.
- HDD가 없으면 `prepare-uploads` 또는 TUI의 `p`를 명시적으로 선택하여 시스템 디스크에 폴더만 준비한다.
- 빈 디렉터리와 잘못된 링크는 백업 후 교체한다. 기존 데이터 디렉터리·파일·마운트와 충돌하면 변경하지 않고 안내한다.
- `link-uploads`로 디스크 재마운트 없이 업로드 링크만 다시 구성한다.
- `/var/log/hddmount.log` 에 모든 마운트/언마운트/포맷 작업 기록 (운영 감사용)
- 동일 용량 디스크 여러 개로 mdadm RAID1 / RAID10 배열 구성(`R`)
- 자동화용 비대화형 CLI 서브커맨드 (`list`/`parts`/`smart`/`mount`/`unmount`/`format-disk`)

## 사용자용 설치 (apt 저장소)

```bash
curl -fsSL https://LeeAn0121.github.io/hddmount-tui/pubkey.gpg \
  | sudo gpg --dearmor -o /usr/share/keyrings/hddmount-tui.gpg

echo "deb [signed-by=/usr/share/keyrings/hddmount-tui.gpg] \
https://LeeAn0121.github.io/hddmount-tui stable main" \
  | sudo tee /etc/apt/sources.list.d/hddmount-tui.list

sudo apt update
sudo apt install hddmount-tui

sudo hddmount
```

기존 설치는 다음 명령으로 갱신한다. 설치·업데이트 자체는 업로드 링크를 변경하지 않는다.

```bash
sudo apt update
apt-cache policy hddmount-tui
sudo apt install --only-upgrade hddmount-tui
dpkg-query -W -f='${Version}\n' hddmount-tui
```

APT 후보 버전과 설치 버전이 모두 `0.3.10`인지 확인한다.
기존 키와 저장소 등록은 그대로 사용한다.

이 저장소를 포크해서 자신의 계정으로 배포하려면 위 주소의 `LeeAn0121`을 자신의
GitHub 사용자/조직명으로 바꾸면 됩니다(저장소 이름도 원하는 대로 변경 가능). `README.md`,
`docs/index.html`의 URL도 함께 바꿔주세요.

## TUI 사용법

`sudo hddmount` 로 실행하면 마법사가 뜹니다.

| 화면 | 키 |
|---|---|
| 디스크 목록 | `↑/↓` 이동, `enter` 선택, `s` SMART 상세, `R` RAID 구성, `q` 종료 |
| 디스크 목록·디스크 없음 | `p` HDD 없이 폴더 준비, 확인 화면의 기본 선택은 아니오 |
| 파티션 선택 | `↑/↓` 이동, `enter` 선택(마운트/포맷), `u` 마운트 해제, `b` 뒤로 |
| 확인/경고 화면 | `y`/`n` 또는 `←/→` + `enter`, 파괴적 작업은 장치 경로 재입력으로 이중 확인 |
| 완료 화면 | `r` 다른 디스크 계속 마운트, `q` 종료 |

RAID 구성은 디스크 목록에서 현재 커서가 있는 디스크와 같은 용량 라벨(예: 4TB)을 가진
디스크들을 후보로 묶어 보여줍니다. 디스크 2개 이상이면 RAID1, 4개 이상(짝수)이면 RAID10도
선택할 수 있습니다. 배열 생성 후에는 일반 마운트 흐름(마운트 포인트 입력 → fstab 등록 여부)
을 그대로 이어서 사용합니다.

## 비대화형 CLI (자동화)

인자를 주고 실행하면 TUI 없이 바로 동작합니다. 프로비저닝 스크립트, cron, config
management 도구 등에서 사용하세요.

```bash
# 디스크 목록 (JSON도 지원)
sudo hddmount list
sudo hddmount list --json

# 특정 디스크의 파티션 목록
sudo hddmount parts --disk sdb --json

# SMART 상태
sudo hddmount smart --disk sdb --json

# 기존 파티션 마운트 (필요하면 --format 으로 ext4 포맷부터)
sudo hddmount mount --partition sdb1 --mountpoint /data/hdd1 --format --fstab

# 마운트 해제
sudo hddmount unmount --partition sdb1
sudo hddmount unmount --mountpoint /data/hdd1

# 디스크 전체 초기화 + 포맷 (+선택적으로 마운트까지)
# --confirm 에 디스크 이름을 다시 입력해야 실제로 실행됩니다.
sudo hddmount format-disk --disk sdb --confirm sdb \
  --mountpoint /data/hdd1 --fstab

# 전체 사용법
hddmount --help
```

모든 CLI 동작은 TUI와 동일하게 `/var/log/hddmount.log` 에 기록됩니다.

## Cloud33 CI4 업로드 경로

별도 데이터 디스크를 사용하는 경우 `/data`에 마운트한다.
다른 경로에 마운트한 디스크를 `/data/uploads`로 자동 연결하지 않는다.

```text
데이터 디스크 → /data
실제 파일    → /data/uploads
/var/www/html/uploads        → /data/uploads
/var/www/html/public/uploads → /data/uploads
```

두 웹 경로는 bind mount가 아닌 심볼릭 링크다.
일반 계정에서 sudo로 실행하면 새 링크와 기존 링크의 소유자를 실행 계정으로 설정한다.
그룹은 실행 계정의 기본 그룹을 사용한다. 이 작업은 링크 대상의 소유권을 변경하지 않는다.
root로 직접 실행하면 기존 링크의 소유권을 유지한다.

기본 그룹이 동일한 이름인 `cmc_admin` 계정에서 실행한 결과는 다음과 같다.

```text
lrwxrwxrwx 1 cmc_admin cmc_admin 13 ... /var/www/html/public/uploads -> /data/uploads
lrwxrwxrwx 1 cmc_admin cmc_admin 13 ... /var/www/html/uploads -> /data/uploads
```
fstab에는 데이터 디스크의 `/data` 마운트만 등록한다.
기존 파티션의 파일시스템과 대상 장치를 확인한 뒤 실행한다.

```bash
# 기존 ext4 데이터 파티션 사용 예시. 실제 장치 이름으로 변경한다.
sudo hddmount mount --partition sdb1 --mountpoint /data --fstab

# 데이터 디스크는 이미 마운트되어 있고 링크만 수정할 경우
sudo hddmount link-uploads
ls -ld /var/www/html/{uploads,public/uploads}

# 두 경로가 같은 저장소를 가리키는지 확인
findmnt /data
readlink -f /var/www/html/uploads
readlink -f /var/www/html/public/uploads
```

링크 작업 전에 웹·Node 업로드 쓰기를 중지한다.
기존 웹 디렉터리에 파일이 있으면 자동 복사·덮어쓰기·삭제하지 않는다.
원본과 `/data/uploads`를 백업하고 이름이 같은 파일의 내용을 비교한 뒤 병합한다.
원본 데이터를 검증된 별도 백업으로 보존하고 웹 경로를 비운 뒤 링크 작업을 다시 실행한다.
빈 폴더와 다른 링크는 각 부모의 `.uploads-before-data-*` 아래에 백업한다.
올바르게 연결된 경로는 재실행해도 변경하지 않는다.

`link-uploads`는 연결 실패 시 비영 종료 코드를 반환한다.
일반 디스크 마운트 중 업로드 연결만 실패하면 마운트를 유지하고 연결 오류를 출력한다.
링크를 만들지 못했다면 CMS 연결이 완료된 상태가 아니다.
실제 업로드 폴더의 웹·PM2 계정 쓰기 권한은 CI4 설치 도구에서 별도로 확인한다.

### HDD 없이 시스템 디스크에 폴더 준비

별도 HDD가 없으면 다음 명령을 명시적으로 실행한다.
실제 저장 위치는 시스템 디스크의 `/data/uploads`이며 두 웹 링크의 경로는 같다.
포맷, 파티션 생성, 마운트, fstab 변경은 하지 않는다.

```bash
# 먼저 웹·Node 업로드 쓰기를 중지한다.
sudo hddmount prepare-uploads
ls -ld /var/www/html/{uploads,public/uploads}
readlink -f /var/www/html/uploads
readlink -f /var/www/html/public/uploads
```

TUI에서는 디스크 목록 또는 디스크가 없는 화면에서 `p`를 누른다.
확인 화면의 기본 선택은 아니오다. 시스템 디스크 사용에 동의할 때 예를 선택한다.
`uploads`와 `contents`, `csv`, `log`, `monitor`, `photo`, `rrd`, `template` 폴더를 준비한다.
새 업로드 폴더만 `www-data` 소유자와 `755` 권한으로 설정한다.
기존 데이터, 기존 폴더의 소유자·권한, `/data`의 다른 파일은 변경하지 않는다.
기존 폴더는 실제 업로드 계정에 쓰기 권한이 있는지 별도로 확인한다.
기존 웹 경로에 데이터가 있으면 자동 이동하지 않고 중단한다.
빈 웹 폴더와 교체 가능한 링크의 백업·복구 규칙은 기존 링크 모드와 같다.
실패 전에 새로 만든 폴더는 임의 삭제하지 않는다.

`/data` 또는 `/data/uploads`가 별도로 마운트되어 있으면 이 모드는 중단한다.
이미 마운트한 데이터 디스크에는 기존 `link-uploads`를 사용한다.
시스템 폴더 모드의 재실행은 `prepare-uploads`를 다시 사용한다.
기본 `link-uploads`는 시스템 디스크로 자동 대체하지 않는다.
시스템 디스크의 남은 용량은 `df -h /data/uploads`로 확인한다.
나중에 HDD를 `/data`에 마운트하면 기존 시스템 폴더가 가려지므로 먼저 백업·이전을 수행한다.

`link-uploads`는 v0.3.7 이상 패키지에서 사용할 수 있다.
이 명령은 링크만 구성하며 디스크 마운트·포맷·기존 데이터 병합은 하지 않는다.
연결 중 오류가 발생하면 이번에 교체한 경로를 역순으로 복구한다.
복구 오류가 발생하면 출력된 백업 경로를 보존하고 상태를 확인한다.

## 로컬 개발 빌드

```bash
git clone https://github.com/LeeAn0121/hddmount-tui.git
cd hddmount-tui
go mod tidy        # go.sum을 완성합니다 (최초 1회)
go build -o hddmount ./cmd/hddmount
sudo ./hddmount
```

## 프로젝트 구조

```
cmd/hddmount/         진입점 (root 권한 체크, CLI 서브커맨드 분기, TUI 실행)
internal/diskutil/    lsblk/parted/mkfs.ext4/mount/fstab/smartctl/mdadm 등 시스템 조작 로직
internal/ui/          Bubbletea 화면(디스크 목록 → 파티션 선택 → 확인 → 마운트 → 요약, SMART, RAID)
docs/                 GitHub Pages 랜딩 페이지 소스 (gh-pages 배포 시 자동 반영)
.goreleaser.yaml      amd64/arm64 빌드 + .deb 패키징 설정
.github/workflows/    release.yml(빌드·릴리스) + apt-repo.yml(APT 저장소 + Pages 발행)
                     compatibility.yml(Ubuntu 버전별 패키지 설치·외부 도구 검사)
```

## 릴리스 만들기

Windows 작업 폴더에서는 `powershell -NoProfile -File scripts/check-source.ps1`로
테스트·vet·Linux amd64/arm64 빌드를 검사한다.

버전은 [Semantic Versioning](https://semver.org/)을 따릅니다: `MAJOR.MINOR.PATCH`
(하위 호환 깨짐 / 기능 추가 / 버그 수정). 정식 배포 전 테스트 태그가 필요하면
`v1.0.0-alpha`, `-beta`, `-rc`, `-dev` 접미사를 사용하세요.

```bash
# master에서 테스트·vet·Linux amd64/arm64 빌드를 먼저 검증한다.
git tag -a v0.3.10 -m "v0.3.10 업로드 링크 소유권 수정 배포"
git push origin v0.3.10
```

태그를 푸시하면 `release.yml`이 goreleaser로 `linux/amd64`, `linux/arm64` 바이너리와
`.deb` 패키지를 빌드해 GitHub Release에 올리고, 이어서 `apt-repo.yml`이 그 `.deb`를
받아 `gh-pages` 브랜치에 실제 APT 저장소(Packages/Release/서명)와 랜딩 페이지를 갱신합니다.

이미 발행한 태그는 이동하거나 재사용하지 않는다.
APT 작업은 해당 태그의 홈페이지 소스를 사용하고 두 아키텍처의 패키지 버전과 체크섬을 검사한다.
`gh-pages`는 일반 푸시로 갱신한다. 충돌하면 원인을 확인한 뒤 작업을 다시 실행한다.
소스 푸시만으로 배포 완료를 판단하지 않는다.
Release 자산, APT 서명·인덱스, Pages 게시와 실제 APT 후보 버전을 모두 확인한다.

Ubuntu에서 배포 결과를 다시 검사하려면 Python 3.9 이상과 `gpg`, `apt`, `dpkg`가 필요하다.
다음 명령은 새 출력 폴더에 자산과 격리된 APT·dpkg 상태를 만든다.
시스템 APT 설정과 실제 업로드 경로는 변경하지 않는다.

```bash
python3 scripts/verify-release.py v0.3.10 --previous v0.3.9 --output dist/verify-v0.3.10
```

검사 범위는 두 아키텍처의 자산·체크섬·APT 후보·다운로드, 서명·인덱스 해시,
amd64의 이전·현재 패키지 바이너리 추출과 CLI 도움말이다.
의존성이 있는 패키지의 실제 설치·업데이트는 Ubuntu 호환성 CI에서 검사한다.
공개 배포 후 `Ubuntu compatibility` 워크플로를 수동 실행할 때 `published_tag`를 지정하면
각 Ubuntu 환경에서 v0.3.9을 설치한 뒤 해당 공개 버전으로 APT 업데이트를 검사한다.
arm64 실행, 실제 디스크 마운트와 운영 서버 업로드는 별도 환경에서 확인한다.

## APT 저장소 서명 키 최초 설정 (1회만)

```bash
gpg --full-generate-key            # RSA 4096, 만료 없음(또는 원하는 기간) 권장
gpg --list-secret-keys --keyid-format=long   # 여기서 keyID 확인

gpg --export-secret-keys --armor <KEYID> > private.asc
gpg --export --armor <KEYID> > public.asc
```

GitHub 저장소 Settings → Secrets and variables → Actions 에 아래 3개를 등록하세요.

| Secret 이름 | 값 |
|---|---|
| `GPG_PRIVATE_KEY` | `private.asc` 파일 내용 전체 |
| `GPG_PASSPHRASE` | 위 키 생성 시 입력한 암호 |
| `GPG_KEY_ID` | `<KEYID>` |

등록 후 `private.asc` 파일은 로컬에서 안전하게 삭제(또는 별도 보관)하세요.

또한 저장소 Settings → Pages 에서 소스를 `gh-pages` 브랜치 `/` 로 지정해야
`https://LeeAn0121.github.io/hddmount-tui` 주소가 열립니다(워크플로우가 API로
자동 설정을 시도하지만, 최초 1회는 직접 확인하는 것을 권장합니다).

## 지원 범위

- OS: Ubuntu 22.04 / 24.04 / 26.04 이상
- 아키텍처: amd64, arm64
- 파일시스템: ext4 (포맷 시 고정)
- RAID: mdadm RAID1 / RAID10 (동일 용량 디스크 필요)

정적 Go 바이너리는 glibc에 의존하지 않는다.
Ubuntu 버전 번호나 코드네임으로 실행을 제한하지 않는다.
APT 저장소의 `stable`은 이 프로젝트의 배포 채널이다.
Ubuntu 코드네임이 아니므로 OS 업그레이드 후에도 같은 저장소 주소를 사용한다.

필수 패키지는 `coreutils`, `parted`, `e2fsprogs`, `util-linux`, `mount`, `psmisc`다.
`.deb`의 `Depends`로 선언하므로 `apt install`이 함께 설치한다.
압축 파일을 직접 설치하거나 `dpkg -i`만 실행한 환경은 이 도구들도 준비한다.
SMART에는 `smartmontools`, RAID와 부팅 설정에는 `mdadm`, `initramfs-tools`가 필요하다.

```bash
sudo apt install smartmontools mdadm initramfs-tools
```

호환성 CI는 22.04·24.04·26.04·26.10과 Ubuntu `devel` 이미지에서 실행한다.
소스 변경·PR·주간 일정과 새 릴리스 발행 전에 검사한다.
패키지 설치, 공개 APT 서명·업데이트, 실제 util-linux 도구, fstab 오류 복구와 업로드 링크 안전성을 확인한다.
두 아키텍처를 빌드하며 Ubuntu 컨테이너 실행 검사는 amd64에서 수행한다.
컨테이너는 호스트 커널을 공유하므로 실제 디스크·재부팅·arm64 실행 검사를 대체하지 않는다.
이후 Ubuntu 버전도 같은 명령 인터페이스를 유지하면 동일 패키지를 사용한다.
미출시 버전은 `devel`의 주간 검사로 변경을 탐지하며, 모든 미래 버전의 호환성을 미리 보장하지 않는다.

util-linux 2.39 이상에서는 `mount --fake`가 마운트 옵션 분석을 생략한다.
따라서 fstab은 마운트를 실행하지 않는 `findmnt --verify --verbose --tab-file`로 검사한다.
검사 실패 시 원본을 복구하고 각 시도의 백업을 별도로 보존한다.
경로의 공백·탭·역슬래시는 fstab 형식으로 이스케이프한다.
외부 명령의 오류 판정은 호스트 표시 언어와 무관하게 C 로캘을 사용한다.
