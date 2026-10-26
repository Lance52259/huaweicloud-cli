# ShowVodStatistics

Querying origin server statistics

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/vod-statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --end_time
    optional    string    query    End time. The format is yyyymmddhhmmss.
    - If **start_time** and **end_time** are not specified, set **start_time** to 00:00:00 on the current day and **end_time** to the current time.
    - If **end_time** is specified but **start_time** is not, the request is invalid.
    - If **start_time** is specified but **end_time** is not, the current time is used as **end_time**.
    - Only data of the past three months can be queried and the time span cannot exceed 31 days.
    - The start time and end time are automatically rounded. The start time is rounded to the hour of the specified time and the end time is rounded to the next hour of the specified time.
  --interval
    optional    integer    query    Query granularity interval.
    
    Possible values:
    - For a time span of 1 day, the values 1 hour, 4 hours, and 8 hours correspond to 3600s, 14,400s, and 28,800s, respectively.
    - For a time span of 2 to 7 days, the values 1 hour, 4 hours, 8 hours, and 1 day correspond to 3600s, 14,400s, 28,800s, and 86,400s, respectively.
    - For a time span of 8 to 31 days, the values 4 hours, 8 hours, and 1 day correspond to 14,400s, 28,800s, and 86,400s, respectively.
    
    Unit: second
    
    If this parameter is not specified, the minimum interval of the corresponding time span is used by default.
  --start_time
    optional    string    query    Start time. The format is yyyymmddhhmmss.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ShowVodStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ShowVodStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "interval": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ShowVodStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  start_time
    string    Statistics start time
  interval
    integer    Statistics interval
  sample_data.[N].storage
    number    Storage space
    
    Unit: GB
  sample_data.[N].storage_warm
    number    Warm Storage space
    
    Unit: GB
  sample_data.[N].storage_cold
    number    Cold Storage space
    
    Unit: GB
  sample_data.[N].transcode
    integer    Transcoding duration
    
    Unit: minute
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interval": 3600,
  "sample_data": [
    {
      "storage": 0,
      "transcode": 0
    }
  ],
  "start_time": "20190528000000"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
