# ListRedisPitrRestoreTime

Query the point in time to which a GeminiDB Redis instance can be restored.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr/restorable-time-periods`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListRedisPitrRestoreTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListRedisPitrRestoreTime --skeleton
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
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ListRedisPitrRestoreTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  restore_time.[N]
    array<string>    **Definition**
    Time points that the Redis backup can be restored to. The time point is in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between calendar and hourly notation of time, and Z indicates the time zone offset.
    **Range**
    N/A
  total_count
    integer    **Definition**
    Total time points that a Redis backup can be restored to.
    **Range**
    N/A
```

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
