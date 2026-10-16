# UpdateSqlLimitingRecordNew

update SQL throttling record

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/update-sql-limiting-record`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    database engine type
  --item_ids
    optional    string    body    SQL throttling rule ID, can be combined, separated by commas
  --max_connection
    optional    integer    body    maximum concurrency
  --max_waiting
    optional    integer    body    maximum wait time
```

## Examples

1. Run `hcloud DAS UpdateSqlLimitingRecordNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateSqlLimitingRecordNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "item_ids": "value",
    "max_connection": 1,
    "max_waiting": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS UpdateSqlLimitingRecordNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  switch_on
    string    switch status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "switch_on": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
