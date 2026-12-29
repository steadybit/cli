# Changelog

## Unreleased

- `audit-log` shows how each change was made in a new column: through the UI, the API, the
  CLI, MCP, SteadyBuddy (marked when it acted in auto mode, without asking), an identity
  provider, or by the platform itself. Entries of a platform release that does not record
  it yet leave the column empty.

## v6.6.2

- The GitHub Action installs the CLI on Windows runners again: Git Bash there no longer
  has `unzip`, so it unpacks the archive with PowerShell instead.

## v6.6.1

- Updated dependencies, among them gojq (v0.12.21), which fixes how `--jq` compares large
  numbers and how its assignment operators, `del` and `delpaths` treat values.

## v6.6.0

- `access-token rotate` gives an access token a new secret without downtime. The token keeps
  its id, name, type, teams and expiry; `--grace-period` lets the previous secret keep working
  for up to 7 days while whatever uses it switches over, and `--expires-at` sets a new expiry,
  or `never`. Needs a platform that knows `POST /api/access-tokens/v2/{id}/rotate`.
- `access-token recreate` is deprecated: it deletes the token and creates one with a new id,
  and the old secret stops working at once. Use `access-token rotate`.
- Updated dependencies, among them the generator of the API client (oapi-codegen v2.9.0)
  and its runtime, which include their latest security fixes.
- Tables label the id column `ID` instead of `Id`.

## v6.5.0

- `team apply` and `apply` warn about each team member the platform left out because its
  username or email is no user of the tenant; before, the team was reported as saved
  without a word. `--validate-members` makes the platform refuse such a team instead.
- `diff` and `apply --dry-run` compare a team's allowed actions, allowed environments
  and members, and an experiment's or template's tags and shared teams, without regard
  to order: the platform keeps them in sets and returns them in an order of its own.
  The fields come from the spec (`uniqueItems`), so new ones are picked up with it.
- `diff` and `apply --dry-run` match a team member listed by email alone, or by
  username alone, and ignore the username or email the platform fills in, so a team
  file can keep user ids out of the repository.
- A team file may leave `wait` and `service-validation` out of `allowedActions`: the
  platform allows them for every team. `diff` and `apply --dry-run` no longer report them
  as removed, which applying could never do, and `team apply`, `diff` and dry runs note
  that the team has them anyway.
- Built with Go 1.27.4, which fixes CVE-2026-97054 in the Go standard library.

## v6.4.1

- `user delete` removes users whose username contains a `/`, such as the base64 subjects
  ADFS issues; the platform answered 404 for them. Needs a platform that knows
  `DELETE /api/users?username=…`.

## v6.4.0

- `experiment run --run-again` starts another run of an experiment that is already
  running; without it, the run in progress is followed, as before. Each run it starts
  sends its own `Idempotency-Key`, kept across the retries of that run, so a retried
  request never starts yet another one. Needs a platform that knows `allowRunningAgain`.
- `schedule create` and `schedule update` take `--run-again` and `--no-run-again`, so a
  schedule runs even when its experiment is still running, and `schedule list` shows it.

## v6.3.0

- `user list` lists the users of the tenant, with their role, teams, what manages them
  (SCIM, an LDAP sync, or Steadybit) and their last login; `--query` narrows it down.
  `user delete` removes a user from the tenant. Both need an admin access token, and
  the platform refuses to remove users that SCIM or an LDAP sync manages.
- The README's installation is split by operating system and lists the Windows archives.

## v6.2.4

- Built with Go 1.27.3, which fixes CVE-2026-111943 in the Go standard library.

## v6.2.3

- Built with Go 1.27.2, which fixes CVE-2026-78667, CVE-2026-78669 and CVE-2026-97031
  in the Go standard library. The release binaries and Linux packages were built with
  Go 1.26.2, the container image with Go 1.26.8.

## v6.2.2

- The README tells how to move a pipeline from the `steadybit/run-experiment` action,
  which is being deprecated, to `experiment run`.
- `execution property set` with a single `--value` sets a list property, such as a
  `STRING_LIST`, to a list of that one value; the platform refused it with "must be a
  list of strings". Found by the platform test, which now covers templates, run
  properties, schedules, services, environments, teams, access tokens, hubs and
  integrations.

## v6.2.1

- `--expect-state RUNNING` (or `PREPARED`, `CREATED`) passes for a run that ended after it
  started. The CLI checks a run every 5 seconds, and a short run can go from being
  prepared to its end between two checks; it failed with "completed, but running was
  expected". A run the platform refused, which never started, still fails.

## v6.2.0

- `experiment run` can do what the `steadybit/run-experiment` GitHub Action does, so that
  pipelines using the action can move to the CLI:
  - `--expect-state` passes once the run reaches a state, which need not be its end, such
    as `FAILED` for an experiment expected to find a weakness, or `RUNNING`, and fails when
    it ends in another; `--expect-reason` also requires the run's reason.
  - `--expectation-retries` and `--expectation-retry-interval` run the experiment again
    when a run did not end as expected.
  - `--busy-retries` and `--busy-retry-interval` wait and try again while another
    experiment is running, whether the platform refuses the run or cancels it right after
    accepting it, instead of asking, failing, or running in parallel as `--yes` would.
  - `--external-id` without `--template` runs the experiment with that external id.
  - The JSON report gives each run's `apiLocation`.
- With `--retries`, the last attempt at a run with validation errors is kept on the
  platform, so the run shows what was wrong; the attempts before it are not.

## v6.1.0

- `experiment run --parallel N` runs up to N of the experiments given with `-f` at once,
  telling the platform they run in parallel on purpose. Each run's lines start with its key,
  a failed run does not stop the others, and the report and job summary cover all of them.
- `experiment run --no-wait` watches the run until it started, for up to 15 seconds, and
  fails when the platform canceled or errored it before it ran. The platform accepts a run
  and then cancels it when another experiment is running, so a pipeline used to pass on a
  run that never ran. A run that fails on its own steps still passes, as it did.
- `execution list` searches the runs of all experiments, most recent first, with every
  filter the API has: teams (and `--exclude-team`), experiment keys, states, environments,
  services, name, and the times a run was created (`--from`/`--to`), requested
  (`--requested-from`/`--requested-to`) and ended (`--ended-from`/`--ended-to`); a date as
  the end of a range takes the whole day, UTC. It prints a table or, with `-t json|yaml`,
  the platform's items, and `--jq` applies. It lists the 20 most recent by default, and
  says on STDERR when `-t` or `--jq` output was cut; `--limit 0` lists all.
  `--fail-on-match` exits with 1 when any run matches, so a pipeline can stop on a failed
  run: `execution list --team ADM --state FAILED ERRORED
  --from 2026-09-28 --fail-on-match`.
- Shell completion completes environment names for `--environment`.
- At a terminal, the CLI tells you once a day when a newer release is out, on stderr, with
  `brew upgrade steadybit` when it was installed with Homebrew. It stays quiet in CI, when
  stderr is not a terminal, for builds that are not releases, and with
  `STEADYBIT_NO_UPDATE_CHECK` set. The check asks GitHub where its latest release is and
  waits for the answer at most a second, once a day.
- `experiment badge -k ADM-1` prints the Markdown that embeds the experiment's status
  badge in a README, `--format html` the HTML and `--format url` the image URL;
  `--tag` prints the badge of a tag instead, which invites to create the experiment
  while there is none. The URLs carry the tenant key, never the access token. The
  tenant key is read from the license, which needs an admin access token; `--tenant`
  gives it otherwise, and with an admin access token must be the token's own tenant.
  The badge is fetched once without the token, so a wrong tenant key fails the command
  rather than showing as a broken image. `-t json|yaml` prints every format at once and
  does not combine with `--format`.
- `target stats` counts the targets of each type in the tenant, optionally only those
  matching a target query (`-q`), as a table or with `-t json|yaml` as the platform
  sends it.
- `license show` prints the tenant's license, when it expires, and how much of each
  limit is used; `-t json|yaml` prints the platform's summary. `license report`
  downloads the license usage report, a zip archive, under the platform's name without
  overwriting a file, or to `-o`. Both need an admin access token.
- `export --tenant -d dir` writes the tenant's configuration, to keep in Git: experiment
  templates, environments, teams, property definitions, hubs, webhook, Slack and preflight
  integrations and custom service profiles. `diff -d dir` and `apply -d dir [--dry-run]`
  take such a directory as they take a team's, and apply property definitions,
  environments, teams, hubs, templates, integrations and profiles in that order, before
  services, experiments and schedules. Hubs are synchronized as they are applied, so
  that the service profiles find the templates they name. Hubs the platform connects
  itself, templates imported from a hub and Steadybit's service profiles are left out,
  as every platform has them. Teams are kept without their id, which differs between
  platforms, and matched by their key; `team apply` no longer sends the id, which the
  platform ignores.
- Credentials of integrations are masked in exported files, and never printed by `diff`.
  A masked value matches whatever the platform holds, so that an exported tenant shows no
  drift and applies again: integrations that match are not applied, as the platform keeps
  no secret it is not sent, and `integration ... apply` sends the stored header values and
  Slack URLs in place of their masks, and leaves out a file with a masked secret that
  matches the platform.
- Experiment templates, environments, teams, property definitions, hubs and integrations
  have a `diff`, and their `apply` a `--dry-run`. The actions a team is given when sent
  none, and the target attributes a webhook reports when sent none, are not differences.
- Linux packages: a signed `steadybit-cli` `.deb` and `.rpm`, with shell completions, are
  attached to every release (`steadybit-cli_amd64.deb`, `steadybit-cli_arm64.rpm`, …).

## v6.0.1

- `experiment apply` and `experiment run` no longer send a `version` from the file. The
  platform now rejects a stale one with `409 Conflict`, so a file downloaded from the UI,
  which carries one, failed to apply once the experiment was edited after the download.
  The file wins, as it did before; files written by `get`, `dump` and `export` never had
  a `version`.

## v6.0.0

- **The CLI is now a single binary written in Go, and no longer needs Node.js.** It is
  installed with `brew install steadybit/tap/steadybit`, downloaded from the GitHub
  releases, installed with `go install`, or used as the `steadybit/cli` container image,
  now 18 MB instead of 249 MB.
- **Breaking:** the CLI is no longer published to npm; `steadybit@5.0.0` there is the last
  version. Uninstall it with `npm uninstall -g steadybit` and install the binary. Commands,
  flags, messages, exit codes, profiles in `~/.steadybit` and the `STEADYBIT_*` variables
  are unchanged, and files written by `get`, `dump` and `export` are byte for byte as
  before.
- Writing the key of a new experiment, or the id of a new schedule, service or other
  resource, back into its YAML file no longer rewrites the file: the key is added at the
  top and comments, anchors and formatting are kept. A file where a line in front would
  not do, such as a flow mapping `{...}`, is written out again as before.
- Shell completion: `steadybit completion bash|zsh|fish|powershell`, which completes
  experiment keys, team keys and the ids of templates, schedules, services and profiles
  from the platform.
- **Interrupting `experiment run --wait` now cancels the run it started**, before exiting
  with 130 (Ctrl-C) or 143 (SIGTERM, as CI runners send when a job is cancelled), so an
  aborted pipeline no longer leaves an attack running. `--keep-running-on-interrupt` keeps
  the previous behaviour.
- `experiment run --wait` gains `--timeout` (cancel and fail a run that takes too long),
  `--report` (a JUnit report with a test case per step, or JSON) and `--show-steps`. In
  GitHub Actions a summary of every run is added to the job summary.
- `diff` for experiments, schedules, services and service profiles shows how files differ
  from the platform, and exits with 2 when they do; `apply --dry-run` reports what an
  apply would change.
- `export --team X -d dir`, `apply -d dir` and `diff -d dir` keep a team's experiments,
  schedules, services and custom service profiles in Git as one project.
- Every listing prints the platform's items with `-t json` or `-t yaml`, and `--jq` filters
  the JSON any command prints, without jq installed.
- `execution watch` follows a run live; `experiment init` creates an experiment from a
  template by asking for its placeholders.
- `--profile <name>` uses a configured profile for one command.
- `config profile add` asks only for what its options leave out, and refuses an empty
  `--token`, as `-t "$STEADYBIT_TOKEN"` passes when the variable is unset.
  `config profile select` and `remove` take the profile name as an argument, refuse a
  name that is not a profile, and say what they did; `remove` asks first on a terminal
  (`--yes` skips it).
- A GitHub Action, `uses: steadybit/cli@v6`, installs the CLI on a runner.
- `template apply` and `template delete` manage experiment templates as files in Git, and
  `template import` imports templates from a connected hub.
- `environment` commands to `list`, `get`, `apply` and `delete` environments, and
  `environment variable` to get, merge or replace their variables.
- `team` commands to `list`, `get`, `apply` and `delete` teams, `team member` to list, add,
  remove or replace their members, and `team environment` to do the same with the
  environments they may use.
- `user invite` invites users by email, optionally into a team.
- `access-token` commands to `list`, `create`, `recreate` and `delete` API access tokens. A
  new token is printed once; `-t json` prints only its id and value for a script to read.
  `recreate` keeps the expiry of the token it replaces unless `--expires-at` says otherwise.
- `integration webhook|slack|preflight|preflight-action` commands to `list`, `get`, `apply`
  and `delete` integrations. The platform masks secrets when reading them, so `apply`
  refuses a file still holding the mask instead of removing the secret.
- `report` commands print the platform's reports as JSON or YAML: `users`, `teams`,
  `environments`, `experiments-executed`, `experiments-created`, `services-distribution`,
  `services-by-category` and `services-average`. Teams are filtered by key and environments
  by name.
- `audit-log` shows who changed what and when, as a table or with `-t json|yaml`.
- `killswitch status`, `activate` and `deactivate`. Activating asks for confirmation unless
  `--yes` is given, as it stops every running experiment of the tenant.
- `target query` lists the targets of an environment, by type and query, with the
  attributes asked for as columns; `target attribute keys|values` lists what can be
  queried. `action list` and `action get` show the actions experiments can use.
- `hub` commands to `list`, `get`, `apply`, `delete` and `resync` the hubs templates are
  imported from.
- `property definition` and `property association` commands to `list`, `get`, `apply` and
  `delete` the properties experiments and services carry.
- Errors about a missing required flag are worded differently (`required flag(s) "key" not
  set`); they still exit with 1.

## v5.0.0

- `experiment apply --template <id>` creates an experiment from an experiment template, or
  updates the one created before with the same `--external-id`. With `-k` it re-renders an
  existing experiment with new placeholder values. Placeholders are given with
  `-p KEY=VALUE`, from a file with `--placeholders`, or both.
- `experiment run --template <id>` creates and runs an experiment from a template in one
  step, with `--execution-variable` for values that apply to that run only. `--wait`,
  `--retries` and `--allowParallel` work as for any other run.
- `template list` and `template get` find templates and their placeholders;
  `template get --placeholders` writes a placeholders file to fill in.
- `execution` commands for experiment runs: `get`, `cancel`, `property set` and
  `property add` to annotate a run, and `artifact list` and `artifact download` for the
  files its actions attached.
- `schedule` commands to `list`, `get`, `create`, `update`, `enable`, `disable` and `delete`
  experiment schedules, and `apply` to manage them as files in Git, like experiments.
- `service` commands to `list`, `get`, `apply` and `delete` services, managing them as files
  in Git like experiments. `service risk` shows a service's risk, and with `--fail-above`
  fails a pipeline when it is too high. `service experiment` lists, links, unlinks and
  provides (from a profile template) a service's experiments, and `service variable` gets,
  merges or replaces its variables.
- `service-profile` commands to `list`, `get`, `apply` and `delete` service profiles.
- Every command now shows examples in its `--help`.
- Fixed the table printed by `advice validate-status` containing colour escape codes when
  piped. Tables now follow the same terminal check as the rest of the output.
- The CLI's API types are generated from the platform's OpenAPI spec. CI checks them
  against the live platform daily and before every release, so a breaking API change is
  caught before it reaches a pipeline.
- **Breaking:** Node.js 22.13.0 or later is now required. Node.js 18 and 20 have reached
  end of life and the CLI's dependencies no longer support them.
- The CLI is now published as an ES module.
- **Security:** `-v, --verbose` no longer prints the API access token. Commander passes the
  flag on to spawned subcommands, so CI jobs using it had the token in their logs.
- **Security:** requests are only ever sent to the configured platform. An absolute URL in a
  platform response, such as the `Location` header of a started run, now has its origin
  replaced by the configured one so that the access token cannot be sent elsewhere.
- Fixed experiment files being corrupted on `apply` and `get`: merge keys (`<<:`) parsed into
  a literal `"<<"` property and timestamps into strings. `js-yaml` 5 narrowed its default
  schema, and the tag set the CLI relies on is now requested explicitly.
- Fixed `advice validate-status` reporting every advice as not matching, whatever its real
  status. The platform reports `IMPLEMENTED` while the default for `--status` is written
  `Implemented`, and the two were compared exactly, so the check failed even when all
  advice was implemented. Case and the separator are now both ignored, so `IMPLEMENTED`,
  `Implemented` and `action needed` all work.
- Fixed `--wait` failing when the platform returns a relative `Location` header.
- Fixed `experiment get -t json` printing to stdout in a format no JSON reader accepts,
  with unquoted keys and single quotes, so piping it into `jq` failed. Writing to a file
  was unaffected.
- Fixed `--retries` and `--retryInterval` being misparsed when given more than once, which
  could turn `--retryInterval 30 --retryInterval 25` into a 65 second wait. Both now reject a
  non-numeric value instead of silently disabling retries.
- Fixed the "an experiment is already running, run in parallel?" recovery never triggering,
  because the response body it inspects had already been consumed.
- Fixed the rate-limit retry loop waiting out a full window after its final attempt, delaying
  a 429 it already had by up to five minutes.
- `experiment dump` now survives a large tenant. It bounds its concurrent requests instead
  of scaling them with the size of the tenant, paces them to the allowance the platform
  meters (a burst of 100, refilling by 25 every 15 seconds), and no longer discards the
  whole run when one experiment or execution cannot be fetched — those are reported and
  counted, and leave a non-zero exit status so an incomplete dump is not mistaken for a
  complete one. It reports how many experiments it is about to walk, and how long that
  will take, before starting.
- `experiment dump --team <keys...>` restricts the walk to the named teams. An unknown key
  is refused and the accessible ones listed, rather than quietly dumping less than asked.
- Requests that fail in transit, such as a flaky DNS lookup, are retried for methods that
  are safe to repeat. A single such failure used to end a command outright.
- `STEADYBIT_RATE_LIMIT_BURST`, `STEADYBIT_RATE_LIMIT_REFILL` and
  `STEADYBIT_RATE_LIMIT_INTERVAL` override the assumed rate limit for deployments
  configured differently. A value that is not a positive whole number is reported and
  ignored rather than silently changing how hard the CLI polls.
- Replaced `inquirer` with the `@inquirer/*` prompt packages and `colors` with `picocolors`.
- Replaced `node-fetch` with the Node.js built-in `fetch`.
- Dependency updates

## v4.3.2

- Dependency updates

## v4.3.1

- Dependency updates
- Switch to npm trusted publishing

## v4.3.0

- Switch to npm trusted publishing

## v4.2.28

- Dependency updates

## v4.2.26

- Dependency updates

## v4.2.25

- Dependency updates

## v4.2.23

- Dependency updates

## v4.2.22

- Add `--retries` and `--retryInterval` options to `experiment run` command to retry on validation errors (e.g., missing targets)

## v4.2.21

- Dependency updates

## v4.2.20

- Dependency updates

## v4.2.19

- Dependency updates

## v4.2.18

- Dependency updates

## v4.2.17

- Dependency updates

## v4.2.16

- Dependency updates

## v4.2.15

- Dependency updates

## v4.2.14

- Dependency updates

## v4.2.13

- Dependency updates

## v4.2.12

- Dependency updates

## v4.2.11

- Dependency updates
- add --verbose option for request logging

## v4.2.10

- Dependency updates

## v4.2.9

- Dependency updates

## v4.2.8

- add option --allowParallel to run an experiment in parallel to other experiments. e.g.
  `steadybit experiment run -k ADM-1 --allowParallel --yes`

## v4.2.7

- add param forcePersist=true to run an experiment to create always an execution

## v4.2.6

- feat: allow parallel experiment executions

## v4.2.5

- `advice validate-status` - parameter `query` is now optional
- Execution of experiments will now show a link to the ui.

## v4.2.4

- Removed unnecessary dependency

## v4.2.3

- Update base image to node 22 / npm 11 (CVE-2024-21538)

## v4.2.2

- Dependency updates

## v4.2.1

- Dependency updates (CVE-2024-21538)

## v4.2.0

- Dependency updates
- Requires Node >= 18
- Renamed `experiment get-all` to `experiment dump` to prevent misuse.
- Added `advice validate-status`

## v4.1.1

- Dependency updates

## v4.1.0

- Add get-all command to fetch all experiments

## v4.0.3

- Experiment execution shows error/failure reason

## v4.0.2

- Fixed experiment execution via key / file

## v4.0.1

- Added support to configure profiles non-interactively

## v4.0.0

- **Breaking:** Policies feature has been removed from CLI and is not longer supported

## v3.0.4

- New `experiment [get|apply|delete]` commands
- New `experiment run -f <file>` to execute experiment from file

## v3.0.3

- Upgrade Node.js version in CLI Docker image to
  avoid [high severity security issues](https://nodejs.org/en/blog/release/v18.12.1/).

## v3.0.2

- Support new exit state `ERRORED` of experiments

## v3.0.1

- Use new team api format

## v3.0.0

- **Breaking:** This version contains breaking changes within the CLI interface. All commands previously found
  under `steadybit service` and `steadybit service-definition` can now be found under `steadybit policy-binding`.
  This was done to remove the problematic term `service` and `service-definition`.
- Update the Node.js version to Node.js 18 within the Docker image.

## v2.10.1

- Adding a new service will yield the services `id` so the API server can figure out a proper one.

## v2.10.0

- Adding `http-client-fault-tolerance` policy to the list of available policies when running `steadybit service init`.

## v2.9.1

- Changed `exec` and `execute` to `run` in all descriptions and commands to align the cli to the platforms wording.
  Added an alias `exec` for backward
  compatibility.

## v2.9.0

- Publish Docker image additionally under the major version, e.g., `steadybit/cli:2`

## v2.8.2

- Add missing `git` dependency to the CLI Docker image.

## v2.8.1

- Maintenance release to retag the Docker image.

## v2.8.0

- `steadybit experiment exec` can be used to execute single experiments.

## v2.7.1

- initial version of the CLI Docker image.

## v2.7.0

- Correct license file header.
- Execute tasks via `steadybit service exec`.

## v2.6.1

- Added a confirmation dialog if the user did not select any policies.

## v2.6.0

- Improve first-user experience when using the CLI.

## v2.5.0

- Fail hard when an incompatible Node.js version is used.
- Upgrade versions of policies suggested via `steadybit service init` to `0.2.2`.
- Provide additional help when a conflict occurs while running `steadybit service apply`.

## v2.4.0

- `steadybit config profile add` now provides guidance w.r.t. the API access token creation.

## v2.3.0

- `steadybit service init` now has an improved policy selection process.

## v2.2.0

- Node.js v14 support.
- `steadybit service init` gives more meaningful error messages in case the Steadybit servers fails to respond
  successfully with teams.
- The service definition file name may now be supplied via the `-f` option. By default, all commands assume that the
  default service definition file name
  is `.steadybit.yml`.
- Print a success message when a service definition was applied.
- Change label from `pending` to `not checked` in `steadybit service verify` output.
- `steadybit def-repo set-version` can be used to modify version numbers in a task and policy definition repository.
- `steadybit def-repo check` can be used to check task and policy definition files in a repository for format,
  consistency and references.

## v2.1.1

- `steadybit service ls` renamed to `steadybit service show`

## v2.1.0

- `steadybit service ls` can be used to get a (filtered) list of policies and tasks.

## v2.0.1

- `steadybit service verify` now correctly terminates with status code `1` when at least one task is either pending or
  failing.

## v2.0.0

- **Breaking:** The service definition yaml format was changed to directly specify policies and tasks instead of desired
  resilience levels.
- **Breaking:** Health definition subsection was removed service definitions.
- **Breaking:** Adapted the `steadybit service verify` behavior so that it is compatible with the reworked API model.
- `steadybit service apply` now helps to resolve conflicts.
- `steadybit service init` now asks for team and environment information.
- `steadybit service apply` now attaches auto-generated tags to the service definition which provide information about
  the repository, commit and ref.

## v1.0.0

- First public release.

## v0.6.1

- `steadybit service verify` exit code is wrong.

## v0.6.0

- List succeeded/failed/pending tasks in `steadybit service verify` output.

## v0.5.0

- Change terminology in `steadybit service init` command to comply with terminology found in the public documentation.
- Add a `steadybit service verify .steadybit.yml` command to compare the actual vs. desired resilience level.

## v0.4.0

- Correct supported Node.js version to `>=16`.
- Send a `User-Agent` header when making Steadybit API calls.
- Add a `steadybit service open .steadybit.yml` command.
- Add the ability to manage configuration profiles via `steadybit config profile`.

## v0.3.0

- Rename `contract` to `service definition`
- Support a `delete` command.
- Rename `establish` to `apply` to be closer to the wording of kubectl.
- Add `steadybit service` as an alias for `steadybit service-definition`.
- Engines field defines unsupported Node.js version. Node.js >=14.17.0 is required because of our `AbortController`
  usage.
- Define correct `Content-Type` header when making API calls with request bodies.

## v0.2.0

- Add validation to the `contract init` command.
- Adapt generated yaml structure to new format.
- Improve documentation.

## v0.1.0

- Initial release for internal testing
