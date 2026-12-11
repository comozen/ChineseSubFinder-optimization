#!/usr/bin/env bash
# asstest.sh — 内嵌字幕轨导出方式对照测试
#
# 背景：SubHUB 的 ExportEmbeddedSubContent 用 `-c copy -f srt` 导出，
# 但内封字幕白名单含 ass/ssa/mov_text/webvtt/ttml，而 srt 容器只认 subrip。
# 本脚本对同一条轨分别跑 copy 和 srt 编码器两条路，看各自退出码和产物。
#
# 用法:
#   ./asstest.sh find <目录>       限量扫描目录，找带 ass/ssa 内嵌字幕轨的视频
#   ./asstest.sh test <视频文件>   对该文件每条文本字幕轨跑对照
#
# 环境变量:
#   MAX_FILES=60        find 模式最多探测多少个文件
#   FIND_TIMEOUT=90     find 模式扫描目录的秒数上限
#   PROBE_TIMEOUT=10    单次 ffprobe 秒数上限
#   EXPORT_TIMEOUT=300  单次导出秒数上限
#   OUTROOT=<dir>       导出产物目录，默认 /tmp/asstest-$$
#   FFMPEG / FFPROBE    指定二进制路径

set -uo pipefail

MODE="${1:-}"
TARGET="${2:-}"

FFMPEG="${FFMPEG:-ffmpeg}"
FFPROBE="${FFPROBE:-ffprobe}"
MAX_FILES="${MAX_FILES:-60}"
FIND_TIMEOUT="${FIND_TIMEOUT:-90}"
PROBE_TIMEOUT="${PROBE_TIMEOUT:-10}"
EXPORT_TIMEOUT="${EXPORT_TIMEOUT:-300}"
OUTROOT="${OUTROOT:-/tmp/asstest-$$}"

# 位图字幕，导成 srt 没意义，测试时跳过以省掉整片扫描
BITMAP_CODECS="dvd_subtitle dvb_subtitle hdmv_pgs_subtitle"

usage() {
	sed -n '2,22p' "$0" | sed 's/^#\{1,\} \{0,1\}//'
	exit 1
}

[ -n "$MODE" ] && [ -n "$TARGET" ] || usage
command -v "$FFMPEG" >/dev/null 2>&1 || { echo "找不到 $FFMPEG"; exit 1; }
command -v "$FFPROBE" >/dev/null 2>&1 || { echo "找不到 $FFPROBE"; exit 1; }
command -v timeout >/dev/null 2>&1 || { echo "找不到 timeout"; exit 1; }

# 每行输出 "绝对流序号,codec_name,language"
probe_subs() {
	timeout "$PROBE_TIMEOUT" "$FFPROBE" -v error -select_streams s \
		-show_entries stream=index,codec_name:stream_tags=language \
		-of csv=p=0 "$1" 2>/dev/null
}

is_bitmap() {
	local c="$1"
	for b in $BITMAP_CODECS; do
		[ "$c" = "$b" ] && return 0
	done
	return 1
}

# grep -c 无匹配时会打印 0 并返回非零，不能再 || echo 0，否则值变成两行
count_in_file() {
	local n
	n=$(grep -c -- "$1" "$2" 2>/dev/null | head -1)
	echo "${n:-0}"
}

# ---------------------------------------------------------------- find
if [ "$MODE" = "find" ]; then
	[ -d "$TARGET" ] || { echo "不是目录: $TARGET"; exit 1; }
	echo "=== 扫描 $TARGET（最多 $MAX_FILES 个文件，${FIND_TIMEOUT}s 上限）==="
	listfile="$OUTROOT.list"
	mkdir -p "$OUTROOT"
	timeout "$FIND_TIMEOUT" find "$TARGET" -maxdepth 4 -type f \
		\( -iname '*.mkv' -o -iname '*.mp4' \) 2>/dev/null | head -"$MAX_FILES" >"$listfile"

	total=$(wc -l <"$listfile" | tr -d ' ')
	echo "待探测文件数: $total"
	echo

	n=0
	while IFS= read -r f; do
		n=$((n + 1))
		subs=$(probe_subs "$f")
		[ -z "$subs" ] && continue
		hit=$(echo "$subs" | awk -F, '$2=="ass" || $2=="ssa"' | head -1)
		if [ -n "$hit" ]; then
			echo "[命中] $f"
			echo "       字幕流: $(echo "$subs" | tr '\n' ' ')"
		fi
	done <"$listfile"

	echo
	echo "=== 扫完，共探测 $n 个文件 ==="
	echo "（没输出 [命中] 就说明这 $MAX_FILES 个文件里没有 ass/ssa 轨，"
	echo "  可以加大 MAX_FILES 或直接指定一个已知带 ASS 轨的文件跑 test 模式）"
	exit 0
fi

# ---------------------------------------------------------------- test
[ "$MODE" = "test" ] || usage
[ -f "$TARGET" ] || { echo "不是文件: $TARGET"; exit 1; }

mkdir -p "$OUTROOT"
echo "=== 文件: $TARGET"
echo "=== ffmpeg: $("$FFMPEG" -version 2>/dev/null | head -1)"
echo "=== 产物目录: $OUTROOT"
echo

subs=$(probe_subs "$TARGET")
if [ -z "$subs" ]; then
	echo "这个文件没有字幕流。"
	exit 1
fi

echo "探测到的字幕流:"
echo "$subs" | sed 's/^/  /'
echo

printf '%-8s %-12s %-10s %-8s %-8s %-8s %-8s\n' \
	流序号 codec 方式 退出码 字节 cue数 残留标签
printf '%s\n' "------------------------------------------------------------------"

while IFS=, read -r idx codec lang; do
	[ -z "${idx:-}" ] && continue

	if is_bitmap "$codec"; then
		printf '%-8s %-12s %-10s %s\n' "$idx" "$codec" "-" "位图字幕，跳过"
		continue
	fi

	for way in copy enc; do
		out="$OUTROOT/stream${idx}.${codec}.${way}.srt"
		if [ "$way" = "copy" ]; then
			err=$(timeout "$EXPORT_TIMEOUT" "$FFMPEG" -v error -y -i "$TARGET" \
				-map "0:$idx" -c copy -f srt "$out" 2>&1 >/dev/null)
		else
			err=$(timeout "$EXPORT_TIMEOUT" "$FFMPEG" -v error -y -i "$TARGET" \
				-map "0:$idx" -c:s srt -f srt "$out" 2>&1 >/dev/null)
		fi
		rc=$?

		bytes=0; cues=0; tags=0
		if [ -f "$out" ]; then
			bytes=$(wc -c <"$out" | tr -d ' ')
			cues=$(count_in_file '-->' "$out")
			# ASS 样式覆盖块 {\an8} {\pos(x,y)} 这类
			tags=$(grep -o '{[\\/][^}]*}' "$out" 2>/dev/null | wc -l | tr -d ' ')
		fi

		printf '%-8s %-12s %-10s %-8s %-8s %-8s %-8s\n' \
			"$idx" "$codec" "$way" "$rc" "$bytes" "$cues" "$tags"

		if [ "$rc" -ne 0 ] && [ -n "$err" ]; then
			echo "         └─ $(echo "$err" | head -1)"
		fi
	done
done <<<"$subs"

echo
echo "=== 残留标签明细（只列非空的）==="
for f in "$OUTROOT"/*.srt; do
	[ -f "$f" ] || continue
	[ -s "$f" ] || continue
	ass_n=$(grep -o '{[\\/][^}]*}' "$f" 2>/dev/null | wc -l | tr -d ' ')
	font_n=$(count_in_file '<font' "$f")
	if [ "$ass_n" -gt 0 ] || [ "$font_n" -gt 0 ]; then
		echo "  $(basename "$f"): {\\...} 块 $ass_n 个, <font> $font_n 行"
		echo "    首行样例: $(grep -m1 -E '\{[\\/]|<font' "$f" | cut -c1-100)"
	fi
done

echo
echo "=== 产物 ==="
ls -la "$OUTROOT" 2>/dev/null
