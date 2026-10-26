# ListAssetDailySummaryLog

Queries daily playback statistics of a media asset.

Before using this API, you need to submit a service ticket to enable the statistics function to trigger a statistics task.

Playback statistics of the past year can be queried.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asset/daily-summary`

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
    required    string    query    End time of the period to be queried. You can query data of the past year, and the time span for one query cannot exceed 90 days.
    
    The format of the end time of the period to be queried is yyyyMMdd000000.
  --start_time
    required    string    query    Start time of the period to be queried. You can query data of the past year, and the time span for one query cannot exceed 90 days.
    
    The format of the start time of the period to be queried is yyyyMMdd000000.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListAssetDailySummaryLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListAssetDailySummaryLog --skeleton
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
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListAssetDailySummaryLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total records.
  summary_results.[N].date
    string    Playback date. The format is yyyyMMdd000000.
  summary_results.[N].link
    string    URL for downloading daily playback statistics files. The validity period is 12 hours.
    
    File content format: [*Domain name*]\t[*Media asset ID*]\t[*Date*]\t[*Playback traffic*]\t[*Playback times*]
    
    Description of playback times statistics:
    - HLS files: When M3U8 files are accessed, the number of playback times is counted. When TS files are accessed, the number of playback times is not counted.
    - For other files, such as MP4 files, if the playback request contains **range** and the value of **start** in **range** is not **0**, the number of playback times is not counted. In other cases, the number of playback times is counted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "summary_results": [
    {
      "date": "20231201000000",
      "link": "http://cdn-log-user-bj4.obs.cn-north-4.myhuaweicloud.com:80/asset-play-summary/05a8aee14d8026a92fcdc018fe235c2c/20231201-asset-play-summary.gz?AccessKeyId=QXBNBGA2GW9EP2XXOYUN\u0026Expires=1701786544\u0026Signature=kZYh0hEos2V**********AHGyXA%3D"
    }
  ],
  "total": 1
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
