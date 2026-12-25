# Executed by /bin/sh on every cold start. Keep services in the foreground
# so the runner can forward SmolVM's stop signal and wait for them.
cd / || exit 1
# Only run root-owned files in trusted directories, never links or files
# writable by group/other. Check the directories again on every start.
safe() {
    [ ! -L "$1" ] || return 1
    case $(stat -c '%u:%a' "$1") in
        0:[57][0145][0145]) return 0 ;;
        *) return 1 ;;
    esac
}
for dir in /etc/vm /etc/vm/boot.d; do
    if ! safe "$dir"; then
        echo "vm boot: missing or unsafe directory $dir" >&2
        exit 1
    fi
done

pids=
stop() {
    trap '' TERM INT
    for pid in $pids; do
        kill -TERM "$pid" 2>/dev/null || :
    done
    wait
    exit 0
}
trap stop TERM INT

for hook in /etc/vm/boot.d/*; do
    [ -f "$hook" ] && [ -x "$hook" ] || continue
    if ! safe "$hook"; then
        echo "vm boot: skipping unsafe hook $hook" >&2
        continue
    fi
    "$hook" </dev/null &
    pids="$pids $!"
done
wait
