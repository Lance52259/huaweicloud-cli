# ChangeStrategy

Modify switch routing strategy

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/jobs/{{job_id}}/route-switch-strategy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM ChangeStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM ChangeStrategy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_id": "string",
    "is_open_api": true,
    "logic_db_name": "string",
    "project_id": "string",
    "switch_route_begin_time": "string",
    "switch_route_end_time": "string",
    "task_id": "string"
  },
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDM ChangeStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
