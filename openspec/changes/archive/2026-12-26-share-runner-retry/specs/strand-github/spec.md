# Spec Delta

## ADDED Requirements

### Requirement: retry unit
The unit `github/retry` SHALL be the files `.github/workflows/retry.yml` and `.github/scripts/retry-without-runner.sh` from the instance's top folder. An instance SHALL have the unit when it has the first. The unit SHALL need no variable, secret or run on GitHub.

#### Scenario: Next to other scripts
- **WHEN** an instance has `retry.yml`, `ci.yml`, and in `.github/scripts/` both `retry-without-runner.sh` and `code-changed.sh`
- **THEN** the unit holds `retry.yml` and `retry-without-runner.sh` only

### Requirement: Repositories with a macOS job
An instance SHALL have a macOS job when a job in one of its workflows has a `runs-on` label that starts with `macos-` or `xcode-`, or a `runs-on` that takes its label from the job's matrix when a value in it starts so. frip SHALL look at no other text for this. A workflow it cannot read counts as having none.

#### Scenario: Label
- **WHEN** a job has `runs-on: macos-latest`, `runs-on: xcode-27`, or `runs-on: [self-hosted, macos-26]`
- **THEN** the instance has a macOS job

#### Scenario: Matrix
- **WHEN** a job has `runs-on: ${{ matrix.os }}` and the matrix `os: [ubuntu-latest, macos-latest]`
- **THEN** the instance has a macOS job

#### Scenario: Name in another place
- **WHEN** `macos-latest` is only in a comment, a job's name or a step, and every job runs on `ubuntu-latest`
- **THEN** the instance has no macOS job

### Requirement: Missing retry
`frip status` SHALL list `retry` as missing from every instance that has a macOS job and not the unit, when the hub has a version of it. An instance without a macOS job, or with `github/retry` under `not_needed`, SHALL NOT be reported as missing it.

#### Scenario: Some repositories
- **WHEN** the hub has a version of `github/retry`, `timbuktu` tests on macOS, `yarkie` does not, and neither has the unit
- **THEN** `timbuktu` is reported as missing `retry`, and `yarkie` is not

#### Scenario: No macOS job any more
- **WHEN** an instance has the unit, and its last macOS job is removed
- **THEN** the unit's version is reported as before, with no issue about the job

### Requirement: What the retry workflow does
The unit's workflow SHALL start when a run of the workflow `CI` or `Release` fails. When a job of it was cancelled without ever having had a runner, and no job failed, it SHALL run the failed jobs again, three times at most, waiting for each to end. It SHALL leave alone a run that a newer one of the same branch replaced. It SHALL name no repository.

#### Scenario: Runner on the second try
- **WHEN** the macOS job of `CI` got no runner, and gets one after the first retry
- **THEN** the run ends as passed, after one retry

#### Scenario: A check that failed
- **WHEN** one job of the run failed, and another got no runner
- **THEN** nothing is run again

#### Scenario: Stopped by hand
- **WHEN** a job was cancelled while it was on its runner
- **THEN** nothing is run again

#### Scenario: Never a runner
- **WHEN** the job gets no runner in three retries
- **THEN** the workflow fails, and says to run the jobs again later
