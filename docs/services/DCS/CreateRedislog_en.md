# CreateRedislog

This API is used to collect Redis run logs.

- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/redislog`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --log_type
    required    string    query    Log type. Currently, only Redis run logs are supported. The value is **run**.
  --query_time
    optional    integer    query    Date offset, indicating that the query starts from the last n days. For example, the value **0** indicates that the logs of the current day are queried, and the value **7** indicates that the logs of the last seven days are queried. Currently supporting 0, 1, 3, 7.
  --replication_id
    optional    string    query    Replica ID, which can be queried from the **Shards and Replicas** page.
```

## Examples

1. Run `hcloud DCS CreateRedislog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS CreateRedislog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "log_type": "value",
    "query_time": 1,
    "replication_id": "value"
  }
}
```

```bash
hcloud DCS CreateRedislog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid logType."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
