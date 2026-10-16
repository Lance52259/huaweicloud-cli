# CheckMigrateLogicDb

Shard Change Pre-Check

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/precheck`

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
  --data_nodes.[N].id
    required    string    body    instance id
  --data_nodes.[N].password
    required    string    body    password
  --data_nodes.[N].user
    required    string    body    instance user
  --new_shard_number
    required    string    body    new shard number
  --is_exclusive
    optional    boolean    body    is exclusive
  --switch_route_begin_time
    optional    string    body    switch route begin time
  --switch_route_end_time
    optional    string    body    switch route end time
```

## Examples

1. Run `hcloud DDM CheckMigrateLogicDb --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CheckMigrateLogicDb --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data_nodes": [
      {
        "id": "value",
        "password": "value",
        "user": "value"
      }
    ],
    "is_exclusive": true,
    "new_shard_number": "value",
    "switch_route_begin_time": "value",
    "switch_route_end_time": "value"
  },
  "path": {
    "db_name": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CheckMigrateLogicDb --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    job id
  pre_check_results
    array    Associated backend DN information
  pre_check_results.error_detail_message
    string    error detail message
  pre_check_results.error_message
    string    error message
  pre_check_results.handling_suggestion
    string    handling suggestion
  pre_check_results.name
    string    name
  pre_check_results.note
    string    note
  pre_check_results.status
    string    status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string",
  "pre_check_results": [
    {
      "error_detail_message": "string",
      "error_message": "string",
      "handling_suggestion": "string",
      "name": "string",
      "note": "string",
      "status": "string"
    }
  ]
}
```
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
