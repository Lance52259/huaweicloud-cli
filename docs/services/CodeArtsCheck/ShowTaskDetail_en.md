# ShowTaskDetail

Query the summary of the defect result based on the check task ID. Including the problem overview, problem status, cyclomatic complexity, and code repetition rate.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/tasks/{{task_id}}/defects-summary`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID
```

## Examples

```bash
hcloud CodeArtsCheck ShowTaskDetail --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID
  task_name
    string    Indicates the task name.
  creator_id
    string    Creator ID.
  git_url
    string    Code Repository Address
  git_branch
    string    Code repository branch. If the MR mode is used, the value is the source branch.
  last_check_time
    string    Last Check Time
  code_line_total
    integer    Total Number of Code Lines
  code_line
    integer    Number of Valid Code Lines
  code_quality
    number    Code quality
  issue_count
    integer    Number of Problems
  risk_coefficient
    number    Dangerous Function
  duplication_ratio
    string    Repetition Ratio
  complexity_count
    integer    Complexity
  duplicated_lines
    integer    Duplicate Rows
  comment_lines
    integer    Number of Comment Lines
  comment_ratio
    string    Comment Ratio
  duplicated_blocks
    integer    Duplicate block
  last_exec_time
    string    Last Executed
  check_type
    string    Check type.
  created_at
    string    Time when the gateway response is created
  cyclomatic_complexity_per_method
    string    Average Code Complexity
  cyclomatic_complexity_per_file
    string    Average Code Complexity (File)
  critical_count
    string    Critical
  major_count
    string    Major
  minor_count
    string    Minor
  suggestion_count
    string    Suggestion
  is_access
    string    Check whether the access control quality is passed.
  trigger_type
    string    Task Triggering Mode
  file_duplication_ratio
    string    File repetition rate
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_type": "source",
  "code_line": 156,
  "code_line_total": 20,
  "code_quality": 147.4,
  "comment_lines": 0,
  "comment_ratio": "0",
  "complexity_count": 0,
  "created_at": "2020-02-20 11:21:11",
  "creator_id": "ecadebb5041146cc96f9780f3d905e20",
  "critical_count": 2,
  "cyclomatic_complexity_per_file": "112.0",
  "cyclomatic_complexity_per_method": "84.0",
  "duplicated_blocks": 0,
  "duplicated_lines": 0,
  "duplication_ratio": "0.0%",
  "file_duplication_ratio": "33.3%",
  "git_branch": "master",
  "git_url": "git@codehub.dev****_02201119.git",
  "is_access": 0,
  "issue_count": 3,
  "last_check_time": "2020-02-20 11:37:46",
  "last_exec_time": "2 minutes 28 seconds",
  "major_count": 1,
  "minor_count": 1,
  "risk_coefficient": 23,
  "suggestion_count": 1,
  "task_id": "435b58ecf7f54c45907c1384d01c94a6",
  "task_name": "CSharp_02201119",
  "trigger_type": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
