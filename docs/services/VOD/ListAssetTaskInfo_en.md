# ListAssetTaskInfo

##Typical Scenarios##
  This API is used to query media asset task information.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asset/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    optional    string    query    Media asset ID.
  --create_time_after
    optional    string    query    Matches tasks created after the specified time (including the time point). The time is in RFC 3339 format (UTC time), for example, 2020-09-01T18:50:20Z.
  --create_time_before
    optional    string    query    Matches tasks created before the specified time (excluding the time point). The time is in RFC 3339 format (UTC time), for example, 2020-09-01T18:50:20Z.
  --end_time_after
    optional    string    query    Matches tasks completed after the specified time (including the time point). The time is in RFC 3339 format (UTC time), for example, 2020-09-01T18:50:20Z.
  --end_time_before
    optional    string    query    Matches tasks completed before the specified time (excluding the time point). The value is a UTC time in RFC 3339 format, for example, 2020-09-01T18:50:20Z.
  --limit
    optional    integer    query    Number of records returned on each page. The default value is **10**, the maximum value is **100**, and the minimum value is **1**.
  --marker
    optional    string    query    Marker. If this parameter is not transferred, the query will start from the first record by default.
  --status
    optional    array<string>    query    Task status.
  --type
    optional    string    query    Task type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListAssetTaskInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListAssetTaskInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "create_time_after": "value",
    "create_time_before": "value",
    "end_time_after": "value",
    "end_time_before": "value",
    "limit": 1,
    "marker": "value",
    "status": [
      "value1"
    ],
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListAssetTaskInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].type
    string    Task type.
  results.[N].asset_id
    string    Media asset ID.
  results.[N].status
    string    Transcoding status.
    - **WAITING**
    - **PROCESSING**
    - **SUCCEED**
    - **FAILED**
  results.[N].create_time
    string    Time when the transcoding task is delivered. The value is a UTC time in RFC 3339 format.
  results.[N].end_time
    string    Time when transcoding ends.
  results.[N].transcode_result.template_name
    string    Transcoding template name.
  results.[N].transcode_result.progress
    integer    Transcoding progress.
  results.[N].transcode_result.start_time
    string    Transcoding start time. The value is a UTC time in RFC3339 format, for example, 2020-09-01T18:50:20Z.
  results.[N].transcode_result.waiting_time
    integer    Waiting duration, in seconds. This field is valid only when the value is not -1.
  results.[N].transcode_result.process_time
    integer    Processing duration, in seconds. This field is valid only when the value is not -1.
  count
    integer    Total number of items that meet the search criteria.
  next_marker
    string    Marker for the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "next_marker": "string",
  "results": [
    {
      "asset_id": "string",
      "create_time": "string",
      "end_time": "string",
      "status": "WAITING",
      "transcode_result": {
        "process_time": 0,
        "progress": 0,
        "start_time": "string",
        "template_name": "string",
        "waiting_time": 0
      },
      "type": "string"
    }
  ]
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
