# Gitlab Spend Timewarrior extension

This [Timewarrior extension](https://timewarrior.net/docs/extensions/) allows to register specially annotated intervals in the [time tracking section](https://docs.gitlab.com/user/project/time_tracking/) of a Gitlab workitem.

## Installation

1. Download the latest executable for your operating system from the [releases page](https://github.com/crossbone-magister/gitlab-spend/releases).
2. Add it to the Timewarrior extension folder as described in the [documentation](https://timewarrior.net/docs/api/).
3. Verify that the extension is active and installed by running `timew extensions`.

## Configuration

Add the following properties to your timewarrior configuration:

|Property|Description|Example value|Notes|
|-|-|-|-|
|`reports.gitlabspend.host`|Gitlab instance to register the intervals to|gitlab.com|The extension assumes the instance is exposed in https|
|`reports.gitlabspend.token`|[Personal access token](https://docs.gitlab.com/user/profile/personal_access_tokens/) to allow the extension to register intervals|glpat-17287173187231najjhdasdas|The token needs to have API permissions for the extension to work. **Note:** The token will be stored as plaintext in the Timewarrior configuration|
|`reports.gitlabspend.dedup`|Enables/Disables [deduplication](#deduplication)|`yes`|The following values are valid to enable deduplication `yes`, `on`, `true`, `1`|

## How it works

The extension will look for intervals that have an annotation in the following format:

```text
gitlab:<gitlab workitem reference>
```

For each interval found, the extension will invoke the [add_spent_time API](https://docs.gitlab.com/api/issues/#add-spent-time-for-an-issue) on the configured gitlab instance passing:

* The String representation of the duration of the interval
* A summary in this format: Project: `<project id>, IID: <work item id>, Duration: <workitem duration>, Date: <interval date in YYYY-MM-DD format>`

Once all intervals have been processed, the extension will print a summary of the execution stating:

* The total number of intervals processed,
* The total number of interval succesfully registered in Gitlab,
* The total number of interval that failed to be registered in Gitlab.

In case of error, the extension will print the status code received from Gitlab together with the interval that caused it. To see the whole response body from Gitlab, run the extension with the [`:debug` hint](https://timewarrior.net/docs/hints/).

> **NOTE:** Due to how the add_spent_time API is designed, the interval will appear as registered in the date of the extension running and not in the date of it beign registered on Timewarrior. Consult the summary for the actual interval date.

## Deduplication

Running the extension on the same range of intervals multiple times will cause those intervals to be tracked each time on Gitlab.
To avoid possible duplication issues you can enable deduplication by running:

```shell
timew config reports.gitlabspend.dedup yes :yes
```

Once enabled, the extension will re-annotate every interval successfully registered on Gitlab with `registered:<previous annotation value>` so that subsequent executions will bypass them.

> As per [guidelines](https://timewarrior.net/docs/api/), the extension will ask for permission before re-annotating the intervals. The prompt can be skipped by adding the `:yes` hint to the command.

## Usage

In a terminal window, run `timew gitlab-spend`, optionally with a filter.

For example, running the following commands on 14-03-2026:

```bash
# Tracking intervals
$ timew track 0900 - 1100 code golang
$ timew annotate @1 gitlab:my-group/my-subgroup/my-project#1

# Invoking extension (with filter on today)
$ timew gitlab-spend :today
```

Will produce the following output:

```bash
Intervals processed: 1
Intervals registered: 1
Intervals registration failed: 1
```

And the Gitlab issue will have the following summary:

```text
Project: my-group/my-subgroup/my-project, IID: 1, Duration: 2h00m0s, Date: 2026-03-14
```

If [deduplication](#deduplication) is enabled, the interval will be re-annotated as `registered:gitlab:my-group/my-subgroup/my-project#1`.
