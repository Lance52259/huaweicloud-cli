# ListRedislog

This API is used to query the Redis run logs.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/redislog`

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
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. Run `hcloud DCS ListRedislog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListRedislog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "log_type": "value",
    "offset": 1
  }
}
```

```bash
hcloud DCS ListRedislog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of records.
  file_list.[N].id
    string    Unique ID of a run log.
  file_list.[N].file_name
    string    Run log file name.
  file_list.[N].status
    string    Run log status.
  file_list.[N].time
    string    Date when run logs are collected. The format is yyyy-MM-dd.
  file_list.[N].group_name
    string    Segment name
  file_list.[N].replication_ip
    string    IP of the copy where the running log is collected
  file_list.[N].backup_id
    string    ID of the log file
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "file_list": [
    {
      "file_name": "redis_192.168.0.142_2021-04-16.log",
      "id": "e79f2d97-e972-41f2-b51c-d18f65f39a45",
      "status": "succeed",
      "time": "2021-04-16"
    }
  ],
  "total_num": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid logType."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
