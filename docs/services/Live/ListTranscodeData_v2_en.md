# ListTranscodeData

Queries the transcoding duration per hour.

The maximum query time span is 31 days. You can query data over the past one year.

Data about the transcoded output duration is delayed for one hour.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/transcode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID, which is the same as that used in the URI. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.The value will be rounded to the nearest hour. For example, if this parameter is set to 2020-08-18T08:20:40Z, the actual query end time will be 2020-08-18T08:00:00Z.If this parameter is left blank, the current time is used by default. The end time must be later than the start time.
  --publish_domain
    optional    string    query    Ingest domain name.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.The value will be rounded to the nearest hour. For example, if this parameter is set to 2020-08-18T07:20:40Z, the actual query start time will be 2020-08-18T07:00:00Z.If this parameter is left empty, data over the past 24 hours is queried by default.
  --stream
    optional    string    query    Stream name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListTranscodeData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListTranscodeData/v2 --skeleton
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
    "publish_domain": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListTranscodeData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  transcode_data_list.[N].spec_list.[N].type
    string    Output specifications. The format is codec_resolution (low-bitrate HD disabled) or codec_PVC_resolution (low-bitrate HD enabled).Codecs include H.264 and H.265. Resolution levels include:4K (3840 x 2160) or lower, 2K (2560 x 1440) or lower, FHD (1920 x 1080) or lower, HD (1280 x 720) or lower, and SD (640 x 480) or lower.
  transcode_data_list.[N].spec_list.[N].value
    number    Duration of transcoded outputs collected at each sampling time, in minutes. A maximum of two decimal places are allowed.
  transcode_data_list.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  summary_list.[N].type
    string    Output specifications. The format is codec_resolution (low-bitrate HD disabled) or codec_PVC_resolution (low-bitrate HD enabled).Codecs include H.264 and H.265. Resolution levels include:4K (3840 x 2160) or lower, 2K (2560 x 1440) or lower, FHD (1920 x 1080) or lower, HD (1280 x 720) or lower, and SD (640 x 480) or lower.
  summary_list.[N].value
    number    Output specifications. The format is codec_resolution (low bitrate HD disabled) or codec_PVC_resolution (low bitrate HD enabled).
    
              Codecs include H.264 and H.265. Resolution levels include:
    
              4K (3840 x 2160) or lower, 2K (2560 x 1440) or lower, FHD (1920 x 1080) or lower, HD (1280 x 720) or lower, and SD (640 x 480) or lower.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "summary_list": [
    {
      "type": "H265_PVC_SD",
      "value": 308.58
    },
    {
      "type": "H265_PVC_HD",
      "value": 264.73
    }
  ],
  "transcode_data_list": [
    {
      "spec_list": [
        {
          "type": "H265_PVC_SD",
          "value": 256.23
        },
        {
          "type": "H265_PVC_HD",
          "value": 128.41
        }
      ],
      "time": "2020-08-18T07:00:00Z"
    },
    {
      "spec_list": [
        {
          "type": "H265_PVC_SD",
          "value": 52.35
        },
        {
          "type": "H265_PVC_HD",
          "value": 136.32
        }
      ],
      "time": "2020-08-18T08:00:00Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: publish_domain"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
