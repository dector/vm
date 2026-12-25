# vm

## SmolVM guest boot hooks (v1)

`vm new dev --on smolvm` configures the machine to launch guest programs on
**every cold start**, including direct `smolvm machine start`. No login or
host-side `vm` process is needed. This is a `vm` convention, not a feature
installed by plain SmolVM. It doesn't change existing VMs or Incus.

**Custom images:** the default replaces the image's `ENTRYPOINT`/`CMD` and
sets the machine user to `0:0` (including the default for `exec` and `vm shell`).
Use `vm new dev --on smolvm --image IMAGE --no-boot` to preserve the image's
command and user. The runner needs `/bin/sh`, `mkdir`, `stat -c`, and a writable
`/etc`. First start reserves `/etc/vm` and fails if it already exists rather
than adopting unknown scripts. `--unuse seed` does not disable boot hooks.

### Detect support inside a guest

```sh
if [ "$(cat /etc/vm/boot.version 2>/dev/null)" = 1 ] && [ -d /etc/vm/boot.d ]; then
    echo 'vm boot hooks v1 supported'
fi
```

The version file contains `1` followed by a newline. Require an exact supported
version and the directory. Don't infer support from PID 1, create the marker
yourself, or treat it as proof that a particular service is running. Installers
running as root should reject symlinks, non-root ownership and group/other
write access on the directories before installing a hook.

### Register a service

As guest root, install a regular executable with a unique, non-hidden name:

```sh
cd /etc/vm/boot.d || exit 1
cat > .example.new <<'SCRIPT'
#!/bin/sh
exec /usr/local/bin/example --foreground
SCRIPT
chmod 0755 .example.new && mv .example.new example
```

Use a temporary hidden file and atomic rename. Don't overwrite another
application's hook. Removing the hook or clearing its executable bits disables
future launches; registration and removal do not start or stop a running service.

- Hooks run **as root**, with `/` as working directory and stdin from `/dev/null`.
  Use absolute paths. Drop privileges before executing user-controlled programs
  or reading user-controlled configuration. Don't put secrets in readable hooks.
- The runner accepts root-owned regular executables (recommended mode `0755`
  or `0700`) without special bits or group/other write permission. It skips
  hidden files and symlinks. Keep both directories root-owned and `0755`.
- Hooks launch concurrently, without dependencies, readiness checks or retries.
  Use `exec` to run a foreground process so the runner can forward `SIGTERM`
  on stop. One failed hook doesn't block others. See output with
  `smolvm machine logs --name dev` on the host.
- SmolVM `--init` creates the directory and marker on first start. The machine's
  persistent command runs the embedded `internal/backend/smolvm/boot.sh` on
  every start. Pause/resume does not rerun hooks. Replacing the machine's
  startup command bypasses the runner; remove the marker if you do so.
