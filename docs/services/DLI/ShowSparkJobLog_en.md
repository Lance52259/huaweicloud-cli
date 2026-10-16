# ShowSparkJobLog

This API is used to query the back-end logs of batch processing jobs.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/batches/{{batch_id}}/log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --batch_id
    required    string    path    ID of a batch processing job.
  --from
    optional    integer    query    Start line of the log to be displayed. By default, the last 100 lines of the log are displayed. If a log file contains fewer than 100 lines, line 0 is the start line.
  --index
    optional    integer    query    Index number of a specified driver log. If a submitted job is retried, multiple driver logs are generated. The default value is 0. This parameter must be used together with the type parameter.
  --size
    optional    integer    query    Number of logs to be queried.
  --type
    optional    string    query    Log type. If type is set to driver, the Spark Driver log will be generated.
```

## Examples

1. Run `hcloud DLI ShowSparkJobLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ShowSparkJobLog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "batch_id": "value",
    "project_id": "value"
  },
  "query": {
    "from": 1,
    "index": 1,
    "size": 1,
    "type": "value"
  }
}
```

```bash
hcloud DLI ShowSparkJobLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  from
    integer    Start index of a log.
  id
    string    ID of a batch processing job.
  log
    array    Log of the current batch processing job.
  total
    integer    Total number of records in a log.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "from": 0,
  "id": "0a324461-d9d9-45da-a52a-3b3c7a3d809e",
  "log": [
    "string"
  ],
  "total": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
