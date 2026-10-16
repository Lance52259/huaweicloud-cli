# ListDbMaskTask

This API is used to query the data masking task execution list.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/server/mask/dbs/templates/{{template_id}}/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    Template ID
  --limit
    optional    integer    query    Page limit
  --offset
    optional    integer    query    Page number
  --workspace_id
    optional    string    query    Workspace ID
```

## Examples

1. Run `hcloud DSC ListDbMaskTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ListDbMaskTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "template_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "workspace_id": "value"
  }
}
```

```bash
hcloud DSC ListDbMaskTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].db_type
    string    Database type
  tasks.[N].end_time
    integer    Task end time
  tasks.[N].execute_line
    integer    Number of executed rows
  tasks.[N].id
    string    Task ID
  tasks.[N].progress
    integer    Progress
  tasks.[N].run_status
    string    Task status
  tasks.[N].start_time
    integer    Task start time
  tasks.[N].task_template_id
    string    Task template ID
  tasks.[N].type
    string    Task type
  total
    integer    Total number of masking tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "db_type": "MySQL",
      "end_time": 1658717568622,
      "execute_line": 100000,
      "id": "xxxxxxxxxxxx",
      "progress": 100,
      "run_status": "FINISHED",
      "start_time": 1658717544469,
      "task_template_id": "xxxxxxxxxxxx",
      "type": "MANUAL"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
