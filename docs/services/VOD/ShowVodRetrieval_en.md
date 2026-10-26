# ShowVodRetrieval

##Typical Scenarios##
 This API is used to query the statistics about data volume after the storage class is changed from Infrequent Access or Archive to Standard.

## Functions ##
 This API is used to query the statistics about data volume after the storage class is changed from Infrequent Access or Archive to Standard.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asset/vod-retrieval`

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
    optional    string    query    End time.
  --interval
    optional    integer    query    Sampling interval, in second. The options include:
    For a time span of 1 day, the supported sampling intervals are 3,600 seconds (1 hour), 14,400 seconds (4 hours), and 28,800 seconds (8 hours).
    For a time span of 2 to 7 days, the supported sampling intervals are 3,600 seconds (1 hour), 14,400 seconds (4 hours), 28,800 seconds (8 hours), and 86,400 seconds (1 day).
    For a time span of 8 to 31 days, the supported sampling intervals are 14,400 seconds (4 hours), 28,800 seconds (8 hours), and 86,400 seconds (1 day).
    If this parameter is not specified, the minimum interval for the corresponding time span is used by default.
  --start_time
    optional    string    query    Start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ShowVodRetrieval --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ShowVodRetrieval --skeleton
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
hcloud VOD ShowVodRetrieval --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  start_time
    string    Start time for statistics collection.
  interval
    integer    Sampling interval.
  sample_data.[N].retrieval_warm
    number    Size of the media file after it is restored from Infrequent Access to Standard.
  sample_data.[N].retrieval_cold
    number    Size of the media file after it is restored from Archive to Standard using the standard retrieval mode.
  sample_data.[N].retrieval_cold_speed
    number    Size of the media file after it is restored from Archive to Standard using the quick retrieval mode.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interval": 0,
  "sample_data": [
    {
      "retrieval_cold": 0,
      "retrieval_cold_speed": 0,
      "retrieval_warm": 0
    }
  ],
  "start_time": "string"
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
