# CreateTranscodingsTemplate

This API is used to create a transcoding template.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/template/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_name
    required    string    body    Application name.
  --domain
    required    string    body    Ingest domain name.
  --quality_info.[N].bitrate
    required    integer    body    The bitrate of transcoding videos.
    Unit: Kbps
    Value range: 40–30,000.
  --quality_info.[N].quality
    required    string    body    Possible values are:
    - lud: ultra high definition, system default name.
    - lhd: high definition, system default name.
    - lsd: standard definition, system default name.
    - lld: smooth, system default name.
    - userdefine: customization of video quality. When filling in userdefine, the templateName field cannot be empty.
  --quality_info.[N].PVC
    optional    string    body    Indicates whether to use narrowband high-definition transcoding. Default value: off.
    Note: This field is no longer maintained, it is recommended to use hdlb.
    Possible values are:
    - on: enabled
    - off: disabled
  --quality_info.[N].bitrate_adaptive
    optional    string    body    Adaptive bit rate parameter, default value: off.
    
    Possible values are：
    - off：Turn off rate adaptation and output the target rate at the set rate.
    - minimum：The target bit rate is output at the minimum value of the set bit rate and the source file bit rate (the bit rate does not increase).
    - adaptive：Adaptive output of target bitrate based on source file bitrate.
  --quality_info.[N].codec
    optional    string    body    Video encoding format. The default value is H264.
    - H264: H.264 is used.
    - H265: H.265 is used.
  --quality_info.[N].gop
    optional    integer    body    Set I frame interval by time.
    
    Unit: seconds
    
    Value range: 0–10. Default value: **2**.
    
    Note: When gop is not 0, set the i-frame interval based on gop, and the iFrameInterval field will not take effect.
  --quality_info.[N].hdlb
    optional    string    body    Indicates whether to enable high-definition and low code, which enhances image quality compared to PVC. Default value: off.
    Tip: When using the hdlb field to enable high-definition and low code, the PVC field does not take effect.
    Possible values are:
    - on: enabled
    - off: disabled
  --quality_info.[N].height
    optional    integer    body    Video short edge (horizontal screen height, vertical screen width).
    Unit: pixels; Default value: 0.
    - H264
    Value range: 32–2160. The value must be a multiple of 2.
    - H265
    Value range: 240–2160. The value must be a multiple of 2.
    Note: If both width and height are 0, the output resolution is consistent with the source; If only one of width and height is 0, the resolution will be scaled in proportion to non zero items.
  --quality_info.[N].iFrameInterval
    optional    integer    body    Maximum I frame interval.
    
    unit: frame
    
    The value ranges from 0 to 500. The default value is **50**.
    
    Note: If you want to set the i-frame interval through iFrameInterval, please set gop to 0 or do not pass the gop parameter.
  --quality_info.[N].i_frame_policy
    optional    string    body    Encoding output I frame strategy, default value: auto.
    
    Possible values are：
    - auto：I frame output according to the set gop duration.
    - strictSync：The encoding output Iframe is completely consistent with the source (if the source is Iframe, the encoding output Iframe; if the source is not Iframe, the encoding is not Iframe), and the gop duration setting is invalid after setting this parameter.
  --quality_info.[N].protocol
    optional    string    body    Protocol types supported for transcoding output. The default is RTMP. Currently, only RTMP is supported.
    - RTMP
    
    The default value is **RTMP**.
  --quality_info.[N].templateName
    optional    string    body    Custom Template Name.
    - Custom Template Name If you need a custom template name, please set the quality parameter to userdefine.
    - Multiple custom template names cannot be duplicated.
    - The custom template name cannot be duplicated with the quality parameter of other templates.
    - If quality is not user-defined, please do not fill in this field.
  --quality_info.[N].video_frame_rate
    optional    integer    body    Transcoding video frame rate.
    Unit: fps
    Default value: 0
    Value range: 0–60. The value **0** indicates that the frame rate remains unchanged.
  --quality_info.[N].width
    optional    integer    body    Video long edge (width of horizontal screen, height of vertical screen)
    Unit: pixels; Default value: 0
    - H264
    Value range: 32–3840. The value must be a multiple of 2.
    - H265
    Value range: 320–3840. The value must be a multiple of 2.
    Note: If both width and height are 0, the output resolution is consistent with the source; If only one of width and height is 0, the resolution will be scaled in proportion to non zero items.
  --trans_type
    optional    string    body    Transcoding stream triggering mode.
    - play: Transcoding is triggered by stream pull.
    - publish: Transcoding is triggered by stream push.
    The default value is **play**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateTranscodingsTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateTranscodingsTemplate/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "live",
    "domain": "play.example.huawei.com",
    "quality_info": [
      {
        "PVC": "on",
        "bitrate": 0,
        "bitrate_adaptive": "off",
        "codec": "H264",
        "gop": 0,
        "hdlb": "off",
        "height": 0,
        "iFrameInterval": 0,
        "i_frame_policy": "auto",
        "protocol": "RTMP",
        "quality": "string",
        "templateName": "templateName_001",
        "video_frame_rate": 0,
        "width": 0
      }
    ],
    "trans_type": "play"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateTranscodingsTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
