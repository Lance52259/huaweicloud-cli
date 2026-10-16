# ShowProjectSummaryV4

Obtaining the Project Overview

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/summary`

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
hcloud ProjectMan ShowProjectSummaryV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bug_statistics.[N].critical_num
    integer    Indicates the number of critical bugs.
  bug_statistics.[N].defect_index
    number    DI
  bug_statistics.[N].module
    string    Module
  bug_statistics.[N].normal_num
    integer    Indicates the number of minor bugs.
  bug_statistics.[N].serious_num
    integer    Number of Major Defects
  bug_statistics.[N].tip_num
    integer    Indicates the number of trivial bugs.
  bug_statistics.[N].total
    integer    Total
  demand_statistics.[N].closed_num
    integer    Closed Qty.
  demand_statistics.[N].module
    string    Module
  demand_statistics.[N].new_num
    integer    Number of new sites.
  demand_statistics.[N].process_num
    integer    Quantity in Development
  demand_statistics.[N].rejected_num
    integer    Rejected Qty.
  demand_statistics.[N].solved_num
    integer    Resolved Issues
  demand_statistics.[N].test_num
    integer    Quantity in the Test
  demand_statistics.[N].total
    integer    Total
  issue_completion_rates.[N].issue_status.closed_num
    integer    Closed Qty.
  issue_completion_rates.[N].issue_status.new_num
    integer    Number of new sites.
  issue_completion_rates.[N].issue_status.process_num
    integer    Quantity in Development
  issue_completion_rates.[N].issue_status.rejected_num
    integer    Rejected Qty.
  issue_completion_rates.[N].issue_status.solved_num
    integer    Resolved Issues
  issue_completion_rates.[N].issue_status.test_num
    integer    Quantity in the Test
  issue_completion_rates.[N].tracker_id
    integer    Work item type. The options are as follows: 2: task; 3: defect /Bug,5Epic,6Feature,7Story.
  project_id
    string    Project ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bug_statistics": [
    {
      "critical_num": 0,
      "defect_index": 1,
      "module": "Statistical Score",
      "normal_num": 1,
      "serious_num": 0,
      "tip_num": 0,
      "total": 1
    }
  ],
  "demand_statistics": [
    {
      "closed_num": 1,
      "module": "Charging",
      "new_num": 1,
      "process_num": 1,
      "rejected_num": 1,
      "solved_num": 1,
      "test_num": 1,
      "total": 1
    }
  ],
  "issue_completion_rates": [
    {
      "issue_status": {
        "closed_num": 1,
        "new_num": 1,
        "process_num": 1,
        "rejected_num": 1,
        "solved_num": 1,
        "test_num": 1
      },
      "tracker_id": 0
    }
  ],
  "project_id": "526cefde62004de2b62b5e8dd2c2b3af"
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
