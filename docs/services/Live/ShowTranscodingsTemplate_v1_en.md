# ShowTranscodingsTemplate

This API is used to query transcoding templates.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/template/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain
    required    string    query    Ingest domain name.
  --app_name
    optional    string    query    Application name.
  --page
    optional    integer    query    Page number,default value: 0
  --size
    optional    integer    query    Number of records on each page.
    
    The value ranges from 1 to 100
    
    The default value is **10**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ShowTranscodingsTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ShowTranscodingsTemplate/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "page": 1,
    "size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ShowTranscodingsTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of elements in the query result.
  domain
    string    Streaming domain name.
  templates.[N].app_name
    string    Application name.
  templates.[N].quality_info.[N].templateName
    string    Custom Template Name.
    - Custom Template Name If you need a custom template name, please set the quality parameter to userdefine.
    - Multiple custom template names cannot be duplicated.
    - The custom template name cannot be duplicated with the quality parameter of other templates.
    - If quality is not user-defined, please do not fill in this field.
  templates.[N].quality_info.[N].quality
    string    Possible values are:
    - lud: ultra high definition, system default name.
    - lhd: high definition, system default name.
    - lsd: standard definition, system default name.
    - lld: smooth, system default name.
    - userdefine: customization of video quality. When filling in userdefine, the templateName field cannot be empty.
  templates.[N].quality_info.[N].PVC
    string    Indicates whether to use narrowband high-definition transcoding. Default value: off.
    Note: This field is no longer maintained, it is recommended to use hdlb.
    Possible values are:
    - on: enabled
    - off: disabled
  templates.[N].quality_info.[N].hdlb
    string    Indicates whether to enable high-definition and low code, which enhances image quality compared to PVC. Default value: off.
    Tip: When using the hdlb field to enable high-definition and low code, the PVC field does not take effect.
    Possible values are:
    - on: enabled
    - off: disabled
  templates.[N].quality_info.[N].codec
    string    Video encoding format. The default value is H264.
    - H264: H.264 is used.
    - H265: H.265 is used.
  templates.[N].quality_info.[N].width
    integer    Video long edge (width of horizontal screen, height of vertical screen)
    Unit: pixels; Default value: 0
    - H264
    Value range: 32–3840. The value must be a multiple of 2.
    - H265
    Value range: 320–3840. The value must be a multiple of 2.
    Note: If both width and height are 0, the output resolution is consistent with the source; If only one of width and height is 0, the resolution will be scaled in proportion to non zero items.
  templates.[N].quality_info.[N].height
    integer    Video short edge (horizontal screen height, vertical screen width).
    Unit: pixels; Default value: 0.
    - H264
    Value range: 32–2160. The value must be a multiple of 2.
    - H265
    Value range: 240–2160. The value must be a multiple of 2.
    Note: If both width and height are 0, the output resolution is consistent with the source; If only one of width and height is 0, the resolution will be scaled in proportion to non zero items.
  templates.[N].quality_info.[N].bitrate
    integer    The bitrate of transcoding videos.
    Unit: Kbps
    Value range: 40–30,000.
  templates.[N].quality_info.[N].video_frame_rate
    integer    Transcoding video frame rate.
    Unit: fps
    Default value: 0
    Value range: 0–60. The value **0** indicates that the frame rate remains unchanged.
  templates.[N].quality_info.[N].protocol
    string    Protocol types supported for transcoding output. The default is RTMP. Currently, only RTMP is supported.
    - RTMP
    
    The default value is **RTMP**.
  templates.[N].quality_info.[N].iFrameInterval
    integer    Maximum I frame interval.
    
    unit: frame
    
    The value ranges from 0 to 500. The default value is **50**.
    
    Note: If you want to set the i-frame interval through iFrameInterval, please set gop to 0 or do not pass the gop parameter.
  templates.[N].quality_info.[N].gop
    integer    Set I frame interval by time.
    
    Unit: seconds
    
    Value range: 0–10. Default value: **2**.
    
    Note: When gop is not 0, set the i-frame interval based on gop, and the iFrameInterval field will not take effect.
  templates.[N].quality_info.[N].bitrate_adaptive
    string    Adaptive bit rate parameter, default value: off.
    
    Possible values are：
    - off：Turn off rate adaptation and output the target rate at the set rate.
    - minimum：The target bit rate is output at the minimum value of the set bit rate and the source file bit rate (the bit rate does not increase).
    - adaptive：Adaptive output of target bitrate based on source file bitrate.
  templates.[N].quality_info.[N].i_frame_policy
    string    Encoding output I frame strategy, default value: auto.
    
    Possible values are：
    - auto：I frame output according to the set gop duration.
    - strictSync：The encoding output Iframe is completely consistent with the source (if the source is Iframe, the encoding output Iframe; if the source is not Iframe, the encoding is not Iframe), and the gop duration setting is invalid after setting this parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": "play.example.huawei.com",
  "templates": [
    {
      "app_name": "live",
      "quality_info": [
        {
          "PVC": "off",
          "bitrate": 4500,
          "codec": "H264",
          "height": 1080,
          "protocol": "HLS",
          "quality": "SD",
          "video_frame_rate": 20,
          "width": 1920
        },
        {
          "PVC": "off",
          "bitrate": 4500,
          "codec": "H264",
          "height": 1080,
          "protocol": "HLS",
          "quality": "HD",
          "video_frame_rate": 20,
          "width": 1920
        }
      ]
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
