# ListRedislog

This API is used to query the Redis run logs.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/redislog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS ListRedislog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS ListRedislog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS ListRedislog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
