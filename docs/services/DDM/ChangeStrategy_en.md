# ChangeStrategy

Modify switch routing strategy

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/jobs/{{job_id}}/route-switch-strategy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --db_name
    required    string    path    Db Name
  --instance_id
    required    string    path    Instance ID
  --job_id
    required    string    path    Job Id
  --instance_id
    optional    string    body    instance id
  --is_open_api
    optional    boolean    body    is open api
  --logic_db_name
    optional    string    body    logic db name
  --project_id
    optional    string    body    project id
  --switch_route_begin_time
    optional    string    body    switch route begin time
  --switch_route_end_time
    optional    string    body    switch route end time
  --task_id
    optional    string    body    task id
```

## Examples

1. Run `hcloud DDM ChangeStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ChangeStrategy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_id": "value",
    "is_open_api": true,
    "logic_db_name": "value",
    "project_id": "value",
    "switch_route_begin_time": "value",
    "switch_route_end_time": "value",
    "task_id": "value"
  },
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM ChangeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
