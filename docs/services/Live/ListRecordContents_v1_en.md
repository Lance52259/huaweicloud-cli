# ListRecordContents

Queries recorded content.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/record/contents`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --start_time
    required    string    query    Start time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  --app
    optional    string    query    Stream application name.
  --end_time
    optional    string    query    End time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100.
  --offset
    optional    integer    query    Page number, starting from 0.
  --publish_domain
    optional    string    query    Ingest domain name.
  --record_type
    optional    string    query    Recording type. The options are **CONTINUOUS_RECORD** and **COMMAND_RECORD**. The default value is **CONTINUOUS_RECORD**.
    - **CONTINUOUS_RECORD**: continuous recording. Recording is triggered when streams are pushed to the recording system.
    
    - **COMMAND_RECORD**: command-based recording. After streams are pushed to the recording system, you must [run commands](RunRecord.xml) to start and stop stream recording.
  --stream
    optional    string    query    Stream name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListRecordContents/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListRecordContents/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "publish_domain": "value",
    "record_type": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListRecordContents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of elements in the query result.
  record_contents.[N].publish_domain
    string    Ingest domain name.
  record_contents.[N].file_name
    string    Recording file name.
  record_contents.[N].app
    string    Application name.
  record_contents.[N].stream
    string    Stream name.
  record_contents.[N].record_format
    string    Recording formats: FLV, HLS, and MP4.
  record_contents.[N].record_type
    string    Recording type. The options are **CONTINUOUS_RECORD** and **COMMAND_RECORD**. The default value is **CONTINUOUS_RECORD**.
    - **CONTINUOUS_RECORD**: continuous recording. Recording is triggered when streams are pushed to the recording system.
    - **COMMAND_RECORD**: command-based recording. After streams are pushed to the recording system, you must [run commands](RunRecord.xml) to start and stop stream recording.
  record_contents.[N].obs_addr.bucket
    string    OBS bucket name.
  record_contents.[N].obs_addr.location
    string    ID of the region where the OBS bucket resides.
  record_contents.[N].obs_addr.object
    string    OBS object path, which complies with the OBS object definition. If this parameter is left empty, recordings will be saved to the root directory.
  record_contents.[N].vod_info.asset_id
    string    VOD media asset ID.
  record_contents.[N].vod_info.play_url
    string    VOD streaming URL.
  record_contents.[N].download_url
    string    OBS download address.
  record_contents.[N].start_time
    string    Recording start time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  record_contents.[N].end_time
    string    Recording end time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  record_contents.[N].duration
    integer    Recording file duration, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "record_contents": [
    {
      "app": "live",
      "download_url": "https://mybucket.obs.cn-north-6.myhuaweicloud.com/Record/publish.zb.huaweicloud.com/live/continuous_record/flv/publish.erf_zb_16_2020-05-20-01-18-42/2020-05-20-01-18-42.flv",
      "duration": 3588,
      "end_time": "2020-05-20T02:18:40Z",
      "file_name": "2020-05-20-01-18-42.flv",
      "obs_addr": {
        "bucket": "mybucket",
        "location": "cn-north-4",
        "object": "Record/publish.zb.huaweicloud.com/live/continuous_record/flv/publish.erf_zb_16_2020-05-20-01-18-42/2020-05-20-01-18-42.flv"
      },
      "publish_domain": "publish.lsb.huaweicloud.com",
      "record_format": "FLV",
      "record_type": "CONTINUOUS_RECORD",
      "start_time": "2020-05-20T01:18:27Z",
      "stream": "publish.erf_zb_16",
      "vod_info": {
        "asset_id": "7fead02b22271d73da75026267803948",
        "play_url": "https://myvod/record/7fead02b22271d73da75026267803948.flv"
      }
    }
  ],
  "total": 2520
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
