#!/usr/bin/env bash
#
# build-mac.sh —— 打包 macOS 版的 MoWen 莫问，并装到 /Applications。
#
#   ./build-mac.sh v0.1.0                打包 v0.1.0 并装到 /Applications
#   ./build-mac.sh v0.1.0 --dry-run      只打包，不安装
#   ./build-mac.sh v0.1.0 --dest ~/Apps  装到别的地方
#   ./build-mac.sh v0.1.0 --dmg          顺便做一个 dmg
#   ./build-mac.sh --help
#
# 版本号写进 mygo.json，也会写进 app 包里的 Info.plist。装之前先看看
# 现在的应用是不是还开着：开着换不进去。
set -euo pipefail

APP_NAME="MoWen 莫问"
ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

die() { printf '%s\n' "$*" >&2; exit 1; }
info() { printf '%s\n' "$*"; }

usage() {
	cat <<EOF
用法：$(basename "$0") <版本号> [选项]

版本号：形如 v0.1.0

选项：
  --dry-run        只打包，不安装
  --dest <目录>   装到这个目录（默认 /Applications）
  --dmg            顺便做一个 dmg
  --force          应用开着也照样装（先把它关掉）
  -h, --help       这段说明
EOF
}

VERSION=""
DEST="/Applications"
DRY_RUN=0
MAKE_DMG=0
FORCE=0

while [ $# -gt 0 ]; do
	case "$1" in
		--dry-run)
			DRY_RUN=1; shift ;;
		--dmg)
			MAKE_DMG=1; shift ;;
		--force)
			FORCE=1; shift ;;
		--dest)
			[ $# -ge 2 ] || die "--dest 后面要写目录"
			DEST="${2/#\~/$HOME}"
			shift 2 ;;
		-h|--help)
			usage; exit 0 ;;
		-*)
			die "看不懂的选项：$1（用 --help 看用法）" ;;
		*)
			if [ -n "$VERSION" ]; then
				die "版本号只能给一个：已经给了 $VERSION，又来了 $1"
			fi
			VERSION="$1"
			shift ;;
	esac
done

if [ -z "$VERSION" ]; then
	printf '版本号（如 v0.1.0）：'
	read -r VERSION || die "没给版本号"
fi

if ! printf '%s' "$VERSION" | grep -Eq '^v?[0-9]+\.[0-9]+\.[0-9]+$'; then
	die "版本号要形如 v0.1.0（收到的是 ${VERSION}）"
fi
NUMBER="${VERSION#v}"

[ -f mygo.json ] || die "找不到 mygo.json，是不是走错目录了"

# 版本号写进 mygo.json：打包时它会进 app 包的 Info.plist。
sed -i '' -E "s/(\"version\"[[:space:]]*:[[:space:]]*\")[^\"]*(\")/\1${NUMBER}\2/" mygo.json
grep -q "\"version\": \"${NUMBER}\"" mygo.json || die "mygo.json 的版本号没改成 ${NUMBER}"

# mygo 在哪儿：PATH 里、GOPATH 或 GOBIN 里、还有这台机器上装过的位置。
find_mygo() {
	if command -v mygo >/dev/null 2>&1; then
		command -v mygo
		return 0
	fi
	for candidate in \
		"$(go env GOPATH 2>/dev/null || true)/bin/mygo" \
		"$(go env GOBIN 2>/dev/null || true)/mygo" \
		"$HOME/go/bin/mygo" \
		"$HOME/.moss/cache/home/.go/bin/mygo"; do
		case "$candidate" in
			"" | /mygo | /bin/mygo) continue ;;
		esac
		if [ -x "$candidate" ]; then
			printf '%s\n' "$candidate"
			return 0
		fi
	done
	return 1
}

MYGO="$(find_mygo || true)"
[ -n "${MYGO}" ] || die "找不到 mygo。装一个：go install github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16"

info "打包 ${VERSION}（mygo：${MYGO}）……"
if [ "$MAKE_DMG" = 1 ]; then
	"${MYGO}" build
else
	"${MYGO}" build -skip-dmg
fi

APP_SRC="$ROOT/build/darwin-arm64/$APP_NAME.app"
[ -d "$APP_SRC" ] || die "打包完了，却找不到 $APP_SRC"

# 包里的版本号得跟说的一样。
PLIST="$APP_SRC/Contents/Info.plist"
PACKED="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$PLIST" 2>/dev/null || true)"
[ "$PACKED" = "$NUMBER" ] || die "包里的版本是 ${PACKED:-空}，不是 ${NUMBER}"

if [ "$DRY_RUN" = 1 ]; then
	info "只打包，不安装：${APP_SRC}（版本 ${PACKED}）"
	exit 0
fi

# 应用开着的话换不进去：先让它自己退下。
RUNNING_PATTERN="$APP_NAME.app/Contents/MacOS"
if pgrep -f "$RUNNING_PATTERN" >/dev/null 2>&1; then
	if [ "$FORCE" = 1 ]; then
		pkill -f "$RUNNING_PATTERN" || true
		sleep 1
	else
		die "$APP_NAME 还在跑，先退出它再装（或者加 --force）"
	fi
fi

mkdir -p "$DEST"
DEST_APP="$DEST/$APP_NAME.app"
# 先放到旁边，拷全了再换过去：拷到一半断了，旧的还在。
STAGE="$DEST/.${APP_NAME}.app.new"
rm -rf "$STAGE"
if ! ditto "$APP_SRC" "$STAGE"; then
	rm -rf "$STAGE"
	die "装不进去：$DEST 写不进去？可以用 sudo 再跑一次：sudo bash $0 ${VERSION}"
fi
rm -rf "$DEST_APP"
mv "$STAGE" "$DEST_APP"

info "装好了：${DEST_APP}（版本 ${PACKED}）"
info "mygo.json 的版本号改成了 ${NUMBER}，记得提交它。"
