package backend

import "fmt"

// PortFreed is the line the FreePortScript prints once the port is free again.
const PortFreed = "free port: done"

// FreePortScript returns a shell script for the server that closes a dead SSH
// session still listening on port. A session is dead when its client has sent
// nothing for 45 s: clients started by this app send a keepalive every 20 s.
// Live sessions and other programs are left alone. Messages go to stderr, the
// only stream the client process reports.
func FreePortScript(port int) string {
	return fmt.Sprintf(freePortScript, port, PortFreed)
}

const freePortScript = `port=%d
say() { echo "free port: $*" >&2; }
[ "$(id -u)" = 0 ] || { say "needs a root login"; exit 1; }
command -v ss >/dev/null || { say "ss (iproute2) not found on the server"; exit 1; }
holders() { ss -ltnp "sport = :$port" | sed -n 's/.*users:(("\([^"]*\)",pid=\([0-9]*\).*/\1 \2/p' | sort -u; }
held=$(holders)
[ -n "$held" ] || { say "nothing listens on $port; check AllowTcpForwarding and PermitListen"; exit 1; }
echo "$held" | while read -r name pid; do
  case $name in sshd*) ;; *) say "$port is used by $name (pid $pid), left alone"; exit 1 ;; esac
  silent=$(ss -tnpi "sport = :${SSH_CONNECTION##* }" | awk -v p="pid=$pid," '/^[^ \t]/ { mine = index($0, p) } mine && match($0, /lastrcv:[0-9]+/) { print substr($0, RSTART + 8, RLENGTH - 8); exit }')
  [ "${silent:-0}" -ge 45000 ] || { say "$port is used by a live SSH session (pid $pid), left alone"; exit 1; }
  say "closing dead SSH session (pid $pid, silent for $((silent / 1000)) s)"
  kill "$pid" || exit 1
done || exit 1
for i in 1 2 3 4 5; do
  [ -n "$(holders)" ] || { echo "%s" >&2; exit 0; }
  sleep 1
done
say "$port is still in use"
exit 1`
