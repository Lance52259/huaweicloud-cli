# CreateTemplateGroup

Customizes a transcoding template group

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/asset/template_group/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --name
    required    string    body    Template group name
  --type
    required    string    body    Template group type
  --auto_encrypt
    optional    integer    body    Whether to automatically encrypt a file
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
    
    Default value: 0
    
    A file must be encrypted and transcoded at the same time. When encryption is required, the transcoding parameter cannot be empty and the output file must be in HLS format.
  --common.audio_codec
    optional    string    body    Audio encoding format. Possible values:
    - 1: AUDIO_CODECTYPE_AAC
    - 2: AUDIO_CODECTYPE_HEAAC1
    - 3: AUDIO_CODECTYPE_HEAAC2
    - 4: AUDIO_CODECTYPE_MP3
    
    The default value is 1.
  --common.hls_interval
    optional    integer    body    Segment file duration, which defaults to 5 seconds
  --common.pvc
    optional    string    body    High definition low code switch
  --common.pvc_version
    optional    string    body    High definition low code version
  --common.video_codec
    optional    string    body    Video encoding format
  --description
    optional    string    body    Template description
  --quality_info_list.[N].audio.bitrate
    optional    integer    body    Audio bitrate, in kbit/s
  --quality_info_list.[N].audio.channels
    optional    integer    body    Number of audio channels. Possible values:
    - 1: AUDIO_CHANNELS_1
    - 2: AUDIO_CHANNELS_2
  --quality_info_list.[N].audio.sample_rate
    optional    integer    body    Audio sampling rate. Possible values:
    - 1: AUDIO_SAMPLE_AUTO
    - 2: AUDIO_SAMPLE_22050
    - 3: AUDIO_SAMPLE_32000
    - 4: AUDIO_SAMPLE_44100
    - 5: AUDIO_SAMPLE_48000
    - 6: AUDIO_SAMPLE_96000
    
    The default value is 1.
  --quality_info_list.[N].format
    optional    string    body    Format
  --quality_info_list.[N].video.bitrate
    optional    integer    body    Bitrate
  --quality_info_list.[N].video.frame_rate
    optional    integer    body    Frame rate (in FPS), which defaults to 1 indicating adaptive frame rate.
  --quality_info_list.[N].video.height
    optional    integer    body    Video height
  --quality_info_list.[N].video.quality
    optional    string    body    Image quality
  --quality_info_list.[N].video.width
    optional    integer    body    Video width
  --status
    optional    string    body    Whether to set the parameter to the default value
  --watermark_template_ids.[N]
    optional    array<string>    body    ID array of the bound watermark template group
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreateTemplateGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateTemplateGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_encrypt": 0,
    "common": {
      "audio_codec": "AAC",
      "hls_interval": 0,
      "pvc": "0",
      "pvc_version": "string",
      "video_codec": "H264"
    },
    "description": "string",
    "name": "string",
    "quality_info_list": [
      {
        "audio": {
          "bitrate": 0,
          "channels": 0,
          "sample_rate": 0
        },
        "format": "MP4",
        "video": {
          "bitrate": 0,
          "frame_rate": 0,
          "height": 0,
          "quality": "FULL_HD",
          "width": 0
        }
      }
    ],
    "status": "1",
    "type": "custom_template_group",
    "watermark_template_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD CreateTemplateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  group_id
    string    Template group ID<br/>
```

## Output Examples

### Successful response example (HTTP 204)

```json
{
  "group_id": "f9b045e0811c482f9de0d436a5927bb6"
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
