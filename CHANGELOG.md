# Changelog

All notable changes to this project are documented here.

## [Unreleased]

### Added

- **`stop-all-release --yes`** releases the global stop (`POST /api/stop-all/release`, administrators), and `stop-all` now says that the stop stays on and how to release it.
- **`login --totp-stdin`** for accounts with a second factor, with its own message when the server asks for a code.
- **`stop` takes several robots**, and every one is tried.

### Fixed

- `flash-all`: a 502, 503 or 504 answer of the server now leaves the slot `unknown` and stops the loop, unless the server says the flashing service is not there (`"available": false`).
- `flash-all --report`: a report that cannot be written is refused before the first slot; if writing fails at the end, the table of the boards is still printed.
- An option given with an empty value is a usage error (exit 2) instead of being read as not given.
- `stop` is sent when the robot and the server are clear even if something else on the line is wrong; what was ignored is reported afterwards (exit 2).
- A saved session the server no longer takes no longer hides `HYDRA_CLI_USER` and `HYDRA_CLI_PASSWORD`.
- `shell --config` keeps the CA file, the permission to use plain http, the session file and the timeout for every line, and so does `shell --timeout`.
- `shell`: `login --password-stdin` reads the next line of the shell's input, which is never run or printed as a command; `plan-simulate --plan -` is refused inside the shell.
- `audit --export` checks the chain of the lines it saves, and honours `--verify` and `--json`.
- `audit` without `--type` or `--robot` treats a missing line as a broken chain (exit 8), and entries without a hash are counted and reported instead of dropped.

### Changed

- **Sample data:** the tests and examples use invented names and addresses.

### Added

- A screenshot of the command line in the README, in the eight languages, from a real run with made-up sample data.

## [0.2.5] - Wider secret redaction and signing tests

### Added

- **Tests for the gaps of `hydra-sign` and `redact`:** keys of another type (EC) and files that are not keys, a missing or unwritable `.sha256`/`.sig`, an empty digest file, a signature of the wrong length, whitespace around a signature, unknown flags, and the JSON/line redaction of booleans, nulls, every number kind, string lists, nested values, empty containers, and a PEM block cut over several lines.

### Changed

- The README in all eight languages states the measured number of automated tests.
- The name and e-mail of the author are now in the file headers.
- The lock of the shared tools records the current text of `tools/status_lights.py` and `tools/universal_readme_check.py`.

### Fixed

- **The secret redaction covers more formats:** `-P` of `mosquitto_pub`/`sub`, `sshpass -p`, `curl -u user:password`, passwords named in other languages, `wpa_psk`, `wifi_pass`, `auth_key`, `access_key`, `?key=` in an address, "the password is ..." and the keys of Google, Stripe, GitLab, HuggingFace and Telegram.
- **The secret redaction leaves source code readable:** `token = open(path)`, `self.token = token`, a type annotation, a comparison and `"Bearer " + token` are no longer altered.

## [0.2.4] - Current shared tools and README, no scheduled workflows

- **The shared project tool is refreshed:** `doctor` counts a CHANGELOG note written right under the version heading, and the ecosystem release check reports a clear problem when `repositories` is not a list.
- **The README is regenerated from its source:** the iOS app is listed as SwiftUI in the related repositories, in the eight languages.

- **The shared tool lock no longer names the removed workflow:** `tools/shared_tools.lock.json` drops `dashboard-dispatch.yml`, which is not part of the repository any more.

- **No workflow runs on a timer any more:** the scheduled triggers (and the notice sent to the central dashboard, where there was one) are removed, so GitHub Actions only works on the software of this repository when it changes or when a person starts it.

## [0.2.3] - Credentials are sent only where they were meant to go

- **Credentials are sent only where they were meant to go:** `logout` and the revocation of a refresh token now refuse plain http to another host like the login does (`HYDRA_CLI_ALLOW_INSECURE=1` is still the way out), and a request that carries a token or a body no longer follows a redirect.
- **`flash-all` sends what the image was signed with:** `--header` or `--header-file` (the `<image>.hdr2` of a release), or `--rollback-counter` and `--key-id`; `--signature-file` also takes the 64 bytes of `<image>.sig2`. The boards of format 2 refuse an update without them.
- **`flash-all` tells a slot that did not answer from one that was refused, and can keep a report:** a timeout or a connection cut after the connection was made, or an answer that cannot be read, is the status `unknown` (the board may be flashing); the loop then stops even with `--keep-going`, and the remaining slots are `not-tried`, unless `--keep-going-after-timeout` is given too. `--report FILE` also writes the result as JSON (the print of the image, the slots and their states) to a file whatever the output is. Tests use a server that does not answer.

- **`deploy --apply --json` no longer says it succeeded when the deployment failed:** the result carries `ok: false` and `applied: false` together with the messages of the updater, and the exit code stays 5. A test covers the failed run in JSON.

## [0.2.2]

- **The SDK pin and the shared tools are up to date:** the SDK dependency names the newest release tag, and the shared tools are the canonical copies again.
- **The CI measures the coverage of the Go tests:** a workflow runs the tests with coverage and prints the functions with the least coverage and the total and fails under a floor of 89.0 % of the statements, the measured value rounded down.
- **README: the platform statement:** a note says that where the README speaks of the CM5 it means the pilot bench that runs today, and that the target platform of HYDRA-UMC, an NVIDIA Jetson Orin NX 16 GB, is a design that has not been built or tested.
- **`flash-all` sends one signed image to the boards of the slots, with a plan and a stop:** `hydra-cli flash-all --image FILE --tier N --hardware-id N --image-version X.Y.Z` goes through slots 0 to 7 (or `--slots 0,2,5`) one after the other with `POST /api/hardware/canota/flash`, carrying the signature (`--signature` or `--signature-file`), `--downgrade-from`, `--target` and `--min-bootloader` the way the server checks them. `--dry-run` prints the plan with the size and sha256 of the image and sends nothing (no login needed); without it `--yes` is needed; every option is checked before the first request; the first slot that fails stops the rest (`--keep-going` goes on); a slot may take 10 minutes. Tested against a stand-in of the server; no board has been flashed with it. 11 tests.

- **`deploy` shows and applies what the device needs through the updater:** `hydra-cli deploy` runs `deploy-plan --json` of HYDRA-UMC-UPDATER (the command is `--updater`, `$HYDRA_CLI_UPDATER` or `hydra-umc-updater`, split like a shell line and started without a shell, so `ssh user@device hydra-umc-updater` works) and prints the plan; with `--apply --yes` it runs the same command with `--apply --yes`, and the updater keeps checking signatures, its `os_deploy` switch, the health check and the way back. The plan must be version 1.0, the output is limited to 4 MiB and cleaned, a command that does not finish is killed. Tested against a stand-in updater; no device has been deployed with it. 14 tests.

- Build version synchronized with `hydra-umc.project.json` and the repository-native version source.

## [0.2.1] - The build test of the repository compiles only on CI or when allowed: for the stacks that compile (rust, go, android, flutter, firmware-c), tools/buildtest.py prints BUILDTEST=SKIPPED with exit status 2 on a plain PC, never a... (and 2 more changes)

- **The build test of the repository compiles only on CI or when allowed:** for the stacks that compile (`rust`, `go`, `android`, `flutter`, `firmware-c`), `tools/build_test.py` prints `BUILD_TEST=SKIPPED` with exit status 2 on a plain PC, never a pass; `ALLOW_LOCAL_BUILD=1` allows it and a CI runner always may. The `python` and `node` stacks are not locked.

- **The answer of `/api/hydra-info` uses the SDK client:** `status`, `doctor`, `scan` and `fleet doctor` decode it into the `ServerDiscovery` type of the Go client of HYDRA-UMC-SDK (`github.com/JuanenRac/HYDRA-UMC-SDK/clients/go`, tag `clients/go/v0.1.0`) instead of a second copy of the contract. Output and exit codes are unchanged.
- **Options are parsed with `flag.FlagSet`:** the target options (`--server`, `--config`, `--timeout`) and every command with options of its own (`claim`, `release`, `limits`, `jog-arm`, `jog`, `table`, `audit`, `scan`, `fleet doctor`, `plan-simulate`, `login`, `metrics`, `manifest validate` and `connections`) declare their options once and read them with the standard library; commands whose only option is `--json` keep a thin helper on the same parser. The order of options and arguments, the messages and the exit codes are unchanged; new tests pin the parser.

## [0.2.0] - A JSON output in every command that prints data, four new read-only commands and shell completion generated from the table of commands

- **`--json` in every command that prints data:** `version`, `stop`, `claim`, `release`, `jog-arm`, `jog`, `table`, `login`, `logout`, `config validate` and `config apply --dry-run` now also print one JSON object with a fixed envelope (`schema_version`, `command`, `ok` and the fields of the command), documented in `docs/CLI_REFERENCE.md`. The text output of every command is unchanged and stays the default; golden files in the tests pin it, together with the help of each command and the four completion scripts. A login result never carries the token.
- **Four new read-only commands:** `connections [clients|events]` (the clients and the sign-in history of the server), `liveness` (the signal of life of each robot), `ecosystem-health` (the health of the services, the certificate and the warnings) and `plan-simulate` (a plan checked by the dry run of the semantic planner, which executes nothing; exit 8 when the plan is rejected). Each answer is checked against the closed shape of its contract before anything is printed, and a malformed one is an error with no output. `plan-simulate` never sends the credential of the server to the planner.
- **Shell completion generated from the table of commands:** the four scripts (`bash`, `zsh`, `fish`, `powershell`) now complete the options of every command, the subcommands and the closed values of some options, all read from the help text of each command instead of a second list. The bash and PowerShell scripts are tested by loading them in the real shell.
- The embedded copy of the project manifest schema follows the SDK again.

## [0.1.9] - staticcheck in the CI, the vulnerability check of the Go libraries and the universal README

- **The notes of the project manifest no longer carry a hand-written test count:** the counts went out of date at every change; the number of tests is stated by the README, which is checked against the code.
- **README in the universal layout:** the README and its seven translations follow the layout that the four families share (22 sections in a fixed order), with an architecture picture and a repository-structure picture drawn from `docs/architecture.json` and `docs/structure.json`; the CI validator checks both pictures and the file tree.

- **The CI looks for known vulnerabilities of the Go libraries (it only warns):** `govulncheck` runs after `staticcheck` and writes a warning in the log when it finds some, without failing the check, because the standard library of the runner can have vulnerabilities that this code does not call.
- **The layout of the README is checked in the CI:** the validator runs `tools/universal_readme_check.py` and lists, as a warning, what differs from the universal layout of the README.
- CI runs `staticcheck` next to `go vet` and the race tests; the one finding (a helper that nothing called) is removed.

## [0.1.8] - Sessions that do not log in on every run and credentials never travel over plain http to another machine

### Firmware and protocol

- **Sessions that do not log in on every run.** `hydra-cli login` signs in once (user from `--user` or `HYDRA_CLI_USER`, password from `HYDRA_CLI_PASSWORD` or `--password-stdin`, never from an option) and saves the token and refresh token in a file only the user can read (`HYDRA_CLI_TOKEN_FILE`, `tokenFile` of a config file, or `hydra-cli/session.json` in the user configuration directory). Later commands use it and renew it with `POST /api/refresh` when the server says the token expired; `hydra-cli logout` revokes the refresh token and removes the file. With only `HYDRA_CLI_USER` and `HYDRA_CLI_PASSWORD`, the CLI logs in at most once per process (a `shell` shares one login) and revokes the refresh token when it exits, so a cron job no longer hits the 5-logins-per-15-minutes limit or fills the server with refresh tokens.
- **Conditional writes.** `claim`, `release`, `jog` and the new `table` take `--if-match REVISION` (a revision printed by `robot` or by an earlier write) or `--if-match current` (the CLI reads the robot first and sends the revision it has now). The request carries it as `If-Match`; when the robot changed in between, the server answers 412, nothing is applied and the CLI exits with code 8 saying which revision the robot is at now. Every successful write prints `Revision: ...` so a script can chain the next one. Without the option nothing changes.
- **Shared secret redaction**: `redact` is a Go port of the common module and passes the same 35 shared vectors (`redact/testdata/vectors.json`); `printable`, through which every text taken from a server is printed, now hides secret shapes as well as control characters, so a token or password in a server answer is never echoed. Go's regexp has no look-behind, look-ahead or back-references, so those are done by hand; a password inside a URL is only recognised up to 1000 characters.

### Tests, builds and checks

- **New commands:** `scan` (finds servers on a private network from their public `/api/hydra-info`; bounded range, no credential, no redirects), `fleet doctor --servers FILE` (the read-only doctor against a list, in parallel, one answer), `stop <robot>` and `stop-all --yes`, `metrics` (reads `GET /metrics`), `manifest validate` (checks `hydra-umc.project.json` files against the schema of the SDK, embedded and compared with the SDK when it is next to this repository), `status --json`, and completion for fish and PowerShell plus the common options.
- CI runs the tests with the race detector.
- The version a binary reports is set by the build scripts from the project manifest (`-ldflags "-X main.Version=..."`; `Version` is now a variable), so it cannot differ from the manifest. The release process signs the published binaries with `hydra-sign` and the HYDRA release key and attaches the `.sha256` and `.sig` files.
- Added `hydra-sign` (`src/cmd/hydra-sign`): `sign` writes `FILE.sha256` and `FILE.sig` (Ed25519 over the contents) for release binaries, `verify` checks them with the public key only, and `pubkey` prints the public half of a key. The private key is only read from the file given and is never printed. The flow and its tests are ready; the release process chooses the key.
- **`hydra-cli <command> --help` (or `-h`) prints the usage of that command alone** and exits 0, whatever else was typed after it, without touching the network or any file (`usage.go`). Tests check that every command has one, that its first line names it, and that every `--option` it documents is one the sources really read.
- **`hydra-cli audit [--limit N] [--type T] [--robot ID] [--verify] [--export FILE] [--json]`** reads the audit record (administrators only), newest line first, and checks the chain of SHA-256 hashes of the lines it was given (a changed line, a replaced line whose successor still names the old one; a filtered window only shows gaps). A broken chain exits with code 8. `--verify` also has the server check the whole record, `--export` saves the lines as stored, and an off or locked-off record, a non-administrator account and an older server each get their own message.
- Tests for the three commands and for the `--if-match` option (the quoted header, `current`, validation, 412), with a fake server.
- Building no longer changes the version; raising it is the explicit `bump` command (`python tools/hydra_project_tool.py bump`). The build scripts only report the version they built, and CI fails if a build script runs a bump.

### Other changes

- **Credentials never travel over plain http to another machine.** A password, a login or a token sent to an `http://` server that is not this machine is refused (exit 3) unless `HYDRA_CLI_ALLOW_INSECURE=1` or `"allowInsecure": true` in the config file (then it only warns). `HYDRA_CLI_CA_FILE` or `"caFile"` adds a private certificate authority for an https server; a file that cannot be used is a configuration error before anything is sent.
- **One HTTP client** for every command: `User-Agent: hydra-cli/<version>`, `X-Hydra-Client: cli`, the CA file and the timeout in one place; `--timeout SECONDS` sets the timeout of one run.
- `doctor` reads a robot-count mismatch once more after a second before failing it (the count in `/api/hydra-info` comes from memory and the one in `/api/settings` from a deferred write to disk).
- **`hydra-cli robot <robot>`** reads one robot (`GET /api/robot/:id`) with its revision and cell (`--json` prints the answer).
- **`hydra-cli table <robot> <x> <y> [--rz N] [--relative]`** moves the XY table in one atomic request. The move is checked as a whole against the limits the server holds for the model before anything is sent, an older server that does not know the command is told apart from a refusal, and the position the server applied is printed.
- **Reservations, safety limits and jog, the same contract as the other clients.** New commands: `claims` (who reserves which robot, `--json`), `claim <robot>` and `release <robot>`, `limits [--robot ID]` (the limits the server holds), `jog-arm <robot> <on|off>` and `jog <robot> <axis> <amount> [--absolute]`.
- Every reservation, release, arming and jog request carries a controller id for the session (`--controller-id`, `HYDRA_CLI_CONTROLLER_ID`, default `hydra-cli-<host>`), so a reservation belongs to this program and not to the whole account.
- The refusals of the server are told apart in plain messages: reserved by another account, by your account on another controller, controller id required, and jog not armed (with the command to arm it). They exit with the new code `8` (refused by the server's rules).
- A jog above the relative or absolute limit of the robot's model is refused before it is sent, nothing is sent when the limits cannot be read, and the warnings of the server are printed and make the command fail. Tab completion and the interactive shell know the new commands.

## [0.1.7] - An aligned robots table, JSON output and exit codes in scripts

- The banner follows the animated style of the ecosystem banners, with the name, the kind and the technologies of the project.
- **`robots` prints an aligned table** whatever the length of the names, and `robots --json` writes the roster as a JSON array (`[]` when the server reports no robots), like `doctor --json`.
- **The interactive shell exits with the code of its last command,** so `echo ... | hydra-cli shell` can be used in scripts, and a failure to read the input is reported instead of ending as a clean exit.
- **`build.bat` writes `SHA256SUMS` with relative paths** (`./linux-amd64/hydra-cli`), the same as `build.sh`, so the file verifies from the release folder.
- **The READMEs in the eight languages list `completion`** among the implemented commands and the architecture diagram shows the config file and the shell completion next to the server.
- Added `tools/hydra_project_tool.py`: the same `validate`, `test`, `version`, `status` and `bump` commands in every repository. The checks run with `HYDRA_UMC_CI=1` and fail if the version changes; only `bump` changes it.

## [0.1.6]

- Maturity is functional: nothing here has been verified on real hardware yet.
- The READMEs say, in the eight languages, what is planned and what has only been tested against fakes, emulators or fixtures, and carry a short safety and security status note.

## [0.1.5] - Server text is printed safely, and config files must name an http(s) server

- **Output safety:** names, versions, products, hostnames and error bodies that come from the server are printed with control characters (newlines, escape sequences) replaced by `?`, so a hostile or broken server can no longer forge extra table rows, status lines or a `DOCTOR=PASS` line, or drive the operator's terminal with escape codes. `--json` output was already escaped.
- **Config files:** `config validate` and `config apply --dry-run` now require an `http://` or `https://` server, like every live command, instead of calling an `ftp://` or `ws://` server valid and letting the next command refuse it.
- 19 new tests (105 in all, 94.8 % statement coverage, up from 86.3 %): the command dispatcher and its exit codes, hostile server text, hostile config files, server and timeout parsing, credential edge cases (blank and padded tokens, unusable login answers) and the exact response-size limit.

## [0.1.4] - Stricter arguments, safer logins, accurate reference

- **Arguments:** `status` and `robots` reject unknown arguments (a mistyped `--sever` no longer silently queries another server), and `--server`/`--config` without a value are usage errors (exit code 2). A server value must be an absolute http(s) URL, a trailing `/` is dropped for every command, and a bad value is a usage error instead of a network error.
- **`status`:** refuses an answer without `appVersion` (a foreign JSON service no longer "passes") and no longer prints the `status: not reported` line the Server never sends.
- **`doctor`:** checks `schema_version` of `/api/hydra-info` (new `hydra-info-schema-version` check) and always emits the `controllers` and `robots` counters in `--json`.
- **Logins:** an HTTP 429 on `POST /api/login` explains the rate limit and points to `HYDRA_CLI_TOKEN`; a warning goes to stderr when a credential would travel over plain `http://` to another machine.
- **Responses over 4 MiB** are now reported as a server error (exit code 5) instead of "server unreachable".
- **Build:** the native binary is built with `CGO_ENABLED=0` (truly static), the step numbering of `build.sh` is fixed, and `run.bat` keeps the CLI exit code and only pauses for an interactive run without arguments.
- **Repo hygiene:** the stale compiled binary that had been committed is untracked and `.gitignore` covers it.
- **Docs:** `docs/CLI_REFERENCE.md` regenerated from the real binary (version, help, server resolution, exit code 7, `doctor` output), the READMEs require Go 1.24 as `go.mod` does, and the manifest lists the real technologies and test count.

## [0.1.3] - Credentials for the authenticated reads, exit code 7, bounded responses

- **`robots` and `doctor` worked against no real Server:** HYDRA-UMC-SERVER only answers `GET /api/settings` to a logged-in account, but the CLI sent it with no credential, so against a current Server both commands ended in `HTTP 401` (exit code 5) while the docs called the read "unauthenticated". The CLI now takes a credential from the environment - `HYDRA_CLI_TOKEN`, or `HYDRA_CLI_USER` and `HYDRA_CLI_PASSWORD` (it logs in with `POST /api/login` for that run; the token wins) - never from a flag, so it stays out of process listings and shell history. `status` and the first request of `doctor` use the public `/api/hydra-info` and never send it. Checked end to end against a real HYDRA-UMC-SERVER process: no credential, wrong password, login and token.
- **New exit code 7:** authentication required or refused (no credential given, a refused login, an expired or invalid token), kept apart from `5` so a script can tell "set a credential" from "the server is broken". Documented in `help`, the README and `docs/CLI_REFERENCE.md`.
- **Bounded responses:** every response is read up to 4 MiB and a larger one is refused (exit code 4), instead of reading whatever an endpoint sends into memory.
- **Tests:** 11 new tests cover a guarded fake server (no credential, wrong token, token, login, wrong password, user without password, token winning over login), that the public endpoint never receives the credential, doctor with a credential, and the size cap (83 tests).
- **Docs:** the README no longer says the settings read is unauthenticated, states that the commands were run against a real Server, and a README in Portuguese (`README_por.md`) joins the other translations.

## [0.1.2] - The JSON contract and unattended use are pinned by tests

- `doctor --json` now has a test pinning its key set (top-level and per check) and asserting
  no terminal colour codes, so automation cannot be broken by a rename unnoticed. A second
  test runs it with nothing on stdin and checks the output never looks like a prompt: the CLI
  handles no credentials and never asks for any.

## [0.1.1] - Real shell completion

New `hydra-cli completion <bash|zsh>` prints a real completion script
for the given shell - the subcommand list it suggests is kept as one
small, explicit slice mirroring `run()`'s own real dispatch table in
main.go, not reflection or a guess. 5 new tests.

## [0.1.0]

- **`hydra-cli doctor --json`** - the diagnostic previously only ever printed
  a single `DOCTOR=PASS ...` prose line, and printed nothing at all to
  stdout on failure. `--json` now emits a structured report instead: a
  `checkId`/`severity`/`status` entry per real check (`hydra-info-reachable`,
  `hydra-info-has-app-version`, `settings-reachable`,
  `controller-count-cross-check`, `robot-count-cross-check`), plus an overall
  `ok` flag and the same facts (`appVersion`, `controllers`, `robots`, ...)
  the plain-text line already reported. A failure still returns the exact
  same error and exit code as before - `--json` only changes what stdout
  carries, never doctor's pass/fail verdict. Plain-text `doctor` (no
  `--json`) is byte-for-byte unchanged.

## [0.0.9] - real cross-platform release packaging

`build.sh`/`build.bat` only ever produced ONE native binary, for running
on the machine doing the build - nothing here ever cross-compiled a real
release for the CM5 itself or an operator's other platforms.

- `build.sh`/`build.bat` now also cross-compile, via Go's own real
  `GOOS`/`GOARCH` (no separate toolchain needed): `linux/amd64`,
  `linux/arm64` (the CM5's own real architecture),
  `windows/amd64`, `darwin/amd64`, `darwin/arm64` - into
  `build/release/<os>-<arch>/hydra-cli(.exe)`, plus a real `SHA256SUMS`
  checksum file over every artifact (`sha256sum` on Linux/macOS/Git
  Bash, falling back to `certutil` on plain Windows `cmd`).
- The existing native build/test/run step is unchanged - this is purely
  additive packaging after it, not a replacement.

## [0.0.8] - `--config` now really drives every live command, not just validation

- Found on code review: `config
  validate`/`config apply --dry-run` already schema-validated a real
  local config file's `server`/`timeoutSec` (`config.go`), but no live
  command ever consulted it - `status`/`robots`/`doctor`/`shell` only
  ever looked at `--server`/`HYDRA_CLI_SERVER`/the compiled-in default,
  with a hardcoded 5s timeout in every one of them.
- **`server.go`** - `resolveServer()` replaced by `resolveTarget()`,
  which resolves BOTH the target server AND the request timeout.
  Precedence for the server: `--server` flag > `--config` file's own
  `"server"` > `HYDRA_CLI_SERVER` env var > the compiled-in default.
  Precedence for the timeout: `--config` file's own `"timeoutSec"` >
  `HYDRA_CLI_TIMEOUT_SEC` env var > a new `defaultRequestTimeout` (5s,
  the same value every command already hardcoded). A malformed/invalid
  `--config` file surfaces the exact same real `ExitConfigError`
  `config validate` already produces - never silently ignored.
- **`main.go`/`robots.go`/`doctor.go`** - `cmdStatus`/`cmdRobots`/
  `cmdDoctor` now call `resolveTarget()` instead of `resolveServer()`
  and build their `http.Client` with the resolved timeout instead of a
  hardcoded `5 * time.Second`. Help text documents the new `--config`
  flag and its `timeoutSec` effect on every live command.
- **`shell.go`** - `hydra-cli shell --config PATH` now persists both the
  resolved server AND timeout as session defaults (`HYDRA_CLI_SERVER`/
  the new `HYDRA_CLI_TIMEOUT_SEC`), the same mechanism `--server` alone
  already used for the server - every command typed afterward inherits
  the config file's target without retyping `--config` each line. A
  `--server`-only session still leaves `HYDRA_CLI_TIMEOUT_SEC` untouched,
  unchanged from before this fix.
- **`tests/`** - real coverage against `net/http/httptest` servers and
  temp-file config fixtures, not mocks: `status`/`robots`/`doctor` each
  gained a test proving `--config` ALONE (no `--server` at all) really
  drives the live HTTP call, plus a real timeout-enforcement test
  (`status`, a handler sleeping 1.2s against a `timeoutSec: 1` config
  file, asserting the request actually aborts around 1s rather than
  waiting out the full handler). `shell` gained a test proving
  `--config` sets both session environment variables. `server_test.go`
  gained precedence tests for the config-file/env-var/flag interplay.
  62/62 tests pass (`go vet`/`go test ./...`/`go build ./...`).
- Still out of scope, on purpose: a standalone `--timeout` flag (only a
  `--config` file sets a custom timeout today) and the fleet-wide
  write commands (`deploy`/`flash-all`/`audit`), both blocked on
  HYDRA-UMC-SERVER's own write endpoints that don't exist yet.

## [0.0.7] - Interactive shell mode

- **`hydra-cli shell [--server URL]`** (`shell.go`, new) - a real REPL:
  reads one command per line and dispatches it through the exact same
  `run()` one-shot invocations use, so shell and one-shot behavior can
  never drift apart. `--server`, if given, sets `HYDRA_CLI_SERVER` for
  the session, reusing the existing environment-variable precedence
  `resolveServer()` already had rather than adding a new one. Real
  quote-aware tokenization (`'...'`/`"..."` group embedded spaces into
  one argument); `exit`/`quit`/Ctrl-D leaves cleanly; nesting a second
  `shell` inside the shell is refused rather than silently recursing.
- 8 new tests covering tokenization, dispatch, EOF handling, the session
  server flag, and the nested-shell refusal - all against a fake
  dispatcher, no real network dependency.
- All 7 READMEs updated.

Verified: `go build`/`go vet`/`go test ./...` all clean, real end-to-end
smoke test of the built binary.

## [0.0.6]

- Build version synchronized with `hydra-umc.project.json` and the repository-native version source.

## [0.0.5] - Stable exit codes, real config validation, honest dry-run apply

- **A real, stable exit-code contract** (`cmd/hydra-cli/exitcode.go`) - every command used to collapse every failure to a bare `exit 1`. Now: `0` ok, `1` unclassified general error, `2` usage error, `3` config error, `4` network error (server unreachable), `5` server error (bad status/response), `6` not implemented. A script wrapping this CLI (CI, a fleet cron job) can branch on *why* a command failed without scraping stderr text, and these codes are meant to stay stable across releases. `status` and `robots` now classify their existing failure paths through this contract instead of an undifferentiated error.
- **`hydra-cli config validate --config PATH`** - real local config file loading (`cmd/hydra-cli/config.go`) and real schema validation: `server` must be a non-empty, absolute URL; `timeoutSec` must be a positive integer. Every real failure mode (missing file, malformed JSON, a value that fails validation) reports a distinct, documented `ExitConfigError`.
- **`hydra-cli config apply --config PATH [--dry-run]`** - the real dry-run-without-a-device operation this gate asks for. `--dry-run` loads and validates the real config, then prints exactly what a live apply would send - proving the real validation path end to end without touching any device or live server. Without `--dry-run` it honestly returns `ExitNotImplemented` rather than pretending to push config to a write endpoint that does not exist yet on HYDRA-UMC-SERVER (see `deploy`/`flash-all` in the roadmap below).
- 24 new tests (`exitcode_test.go`, `config_test.go`) covering every exit-code classification, the full config validation matrix, and both `config apply` paths (dry-run and the honest not-implemented refusal) - 36 tests total, all passing against a real built binary as well as `go test`.

## [0.0.4] - Real `robots` command: a real fleet roster read

- **`hydra-cli robots [--server URL]`** - a real HTTP GET against a live HYDRA-UMC-SERVER's own `GET /api/settings` (already a real, unauthenticated read endpoint - see that project's own `src/server.ts`), printing the real controller/robot roster it reports (name, online status, model, role). The first genuinely "fleet DevOps" command this CLI has, built entirely on an endpoint that already existed rather than needing new server-side work.
- **`src/cmd/hydra-cli/server.go`** - `resolveServer()` factored out of `cmdStatus` so both `status` and `robots` share one real `--server`/`HYDRA_CLI_SERVER`/default resolution instead of two copies that could drift.
- **12 new tests** across `robots_test.go`, `status_test.go`, `server_test.go` - real `net/http/httptest` round-trips (not mocked), including error paths (unreachable server, non-2xx, malformed JSON) and `resolveServer`'s own precedence rules.
- **Real bug found and fixed via an actual end-to-end smoke test**: `robotEntry`/`controllerEntry` originally typed `id` as a Go `int`. Running the real compiled binary against a real, live HYDRA-UMC-SERVER instance (not just the example `data/settings.json` on disk) surfaced a real API inconsistency - a controller's own `id` is a **string** (`"localhost"` for the default local controller) while a robot's own `id` is a **number** - `json.Unmarshal` failed for real on the controller side. Since neither `id` was actually used by the printed output, both were dropped from the structs entirely rather than fought with a custom unmarshaler.
- **`build.sh`/`build.bat`** - now run the real test suite (`go vet` + `go test`) as a required step before compiling; `build.sh`/`build.bat`/`run.sh`/`run.bat` no longer auto-close their window on completion.

## [0.0.0] - Initial scaffolding

- **Go module** (`src/go.mod`, `github.com/JuanenRac/HYDRA-UMC-TOOL-CLI`)
  with a real `cmd/hydra-cli` binary - not a placeholder.
- **`hydra-cli version`** - prints the CLI's own name and version.
- **`hydra-cli help` / `--help` / `-h` / bare invocation** - prints full
  command usage.
- **`hydra-cli status [--server URL]`** - real HTTP client call against a
  HYDRA-UMC-SERVER instance's `GET /api/hydra-info` endpoint (same field
  every other ecosystem client reads - see HYDRA-UMC-STUDIO's About
  dialog); resolves the target from `--server`, then `HYDRA_CLI_SERVER`,
  then `http://localhost:3000`. Fails with a clear error when no server
  is reachable, instead of crashing.
- **`build.sh` / `build.bat`** - bump version, compile, smoke-test the
  binary (`hydra-cli version`).
- **`run.sh` / `run.bat`** - execute the compiled binary, forwarding all
  arguments.
- Fleet-wide operations (`deploy`, `flash-all`, `audit`) described in the
  README are the next milestone; they need
  HYDRA-UMC-SERVER's fleet endpoints to exist first.
