# ListRedisPitrRestoreTime

Query the point in time to which a GeminiDB Redis instance can be restored.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr/restorable-time-periods`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --end_time
    required    string    query    **Definition**
    End time point that the backup can be restored to. The time point is in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between calendar and hourly notation of time, and Z indicates the time zone offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --start_time
    required    string    query    **Definition**
    Start time point that the backup can be restored to. The time point is in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between calendar and hourly notation of time, and Z indicates the time zone offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-300
    **Default Value**
    300
  --offset
    optional    integer    query    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

1. Run `hcloud GaussDBforNoSQL ListRedisPitrRestoreTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListRedisPitrRestoreTime --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListRedisPitrRestoreTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restore_time": [
    "2022-06-01T18:50:20+0800",
    "2022-06-01T18:55:20+0800"
  ],
  "total_count": 2
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
