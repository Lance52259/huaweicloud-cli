# CreateRecordIndex

A recording index is a TS file recorded in HLS video streams. A new M3U8 file is generated based on the specified time range.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/record/indexes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app
    required    string    body    App name
  --end_time
    required    string    body    End time. The format is YYYY-MM-DDTHH:mm:ssZ (UTC time). The maximum interval between the start time and end time is 12 hours. The end time cannot be later than the current time.
  --publish_domain
    required    string    body    Ingest domain name
  --start_time
    required    string    body    Start time. The format is YYYY-MM-DDTHH:mm:ssZ (UTC time). The maximum interval between the start time and end time is 12 hours.
  --stream
    required    string    body    Stream name
  --object
    optional    string    body    OBS path for storing M3U8 files. The following strings can be escaped:  - {publish_domain}  - {app}  - {stream}  - {start_time}  - {end_time}  - {start_time_unix}  - {end_time_unix}**{start_time}**, **{end_time}**, **{start_time_unix}**, and **{end_time_unix}** indicate the actual time when the result is returned. Default value: **Index/{publish_domain}/{app}/{stream}/{stream}-{start_time}-{end_time}**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateRecordIndex/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateRecordIndex/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app": "live",
    "end_time": "2012-06-13T06:00:00Z",
    "object": "{publish_domain}/{app}/{stream}-{start_time}-{end_time}",
    "publish_domain": "push.example.com",
    "start_time": "2012-06-12T18:00:00Z",
    "stream": "stream-example"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateRecordIndex/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  index_url
    string    Index file address
  publish_domain
    string    Ingest domain name
  app
    string    App name
  stream
    string    Stream name
  start_time
    string    Start time. The format is yyyy-MM-ddTHH:mm:ssZ (UTC time). (Actual video start time)
  end_time
    string    End time. The format is yyyy-MM-ddTHH:mm:ssZ (UTC time). (Actual video end time)
  duration
    integer    Recording duration
    Unit: second
  width
    integer    Video width
  height
    integer    Video height
  location
    string    ID of the region where the OBS bucket resides
  bucket
    string    Bucket name
  object
    string    M3U8 file path, which defaults to **Index/{publish_domain}/{app}/{stream}-{start_time}-{end_time}**
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app": "live",
  "bucket": "obs_bucket_name",
  "duration": 600,
  "end_time": "2022-09-01T00:10:00Z",
  "height": 1080,
  "index_url": "http://obs***.com/push.test.com/live/stream01-20220901000000-20220901001000.m3u8",
  "location": "cn-north-5",
  "object": "push.test.com/live/stream01-20220901000000-20220901001000.m3u8",
  "publish_domain": "push.test.com",
  "start_time": "2022-09-01T00:00:00Z",
  "stream": "stream01",
  "width": 720
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Parameter verification failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
