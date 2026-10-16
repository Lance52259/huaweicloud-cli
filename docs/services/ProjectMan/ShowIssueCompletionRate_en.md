# ShowIssueCompletionRate

Obtain the completion rate of work items.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issue-completion-rate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ProjectMan ShowIssueCompletionRate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  issue_completion_rates.[N].issue_status.closed_num
    integer    Indicates the number of closed work items.
  issue_completion_rates.[N].issue_status.new_num
    integer    Indicates the number of new work items.
  issue_completion_rates.[N].issue_status.process_num
    integer    Indicates the number of work items under development.
  issue_completion_rates.[N].issue_status.rejected_num
    integer    Indicates the number of rejected work items.
  issue_completion_rates.[N].issue_status.solved_num
    integer    Indicates the number of resolved work items.
  issue_completion_rates.[N].issue_status.test_num
    integer    Indicates the number of work items under testing.
  issue_completion_rates.[N].tracker_id
    integer    Work item type ID. 1: requirement; 2: task/task; 3: defect /Bug,5Epic,6Feature,7Story
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "issue_completion_rates": [
    {
      "issue_status": {
        "closed_num": 0,
        "new_num": 0,
        "process_num": 0,
        "rejected_num": 0,
        "solved_num": 0,
        "test_num": 0
      },
      "tracker_id": 3
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
