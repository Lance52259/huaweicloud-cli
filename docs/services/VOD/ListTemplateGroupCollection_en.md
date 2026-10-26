# ListTemplateGroupCollection

Queries transcoding template group sets

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/template-collection/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --group_collection_id
    optional    string    query    Template group set ID.
  --limit
    optional    integer    query    Number of records on each page. The value defaults to 10 and ranges from 1 to 100. This parameter is invalid when **group_collection_id** is specified. <br/>
  --offset
    optional    integer    query    Specifies the offset. Default value: 0. This parameter is invalid when **group_collection_id** is specified. <br/>
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListTemplateGroupCollection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListTemplateGroupCollection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_collection_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListTemplateGroupCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  template_group_collection_list.[N].group_collection_id
    string    Template group set ID<br/>
  template_group_collection_list.[N].name
    string    Template group set name<br/>
  template_group_collection_list.[N].description
    string    Template description<br/>
  template_group_collection_list.[N].template_group_list.[N].group_id
    string    Template group ID<br/>
  template_group_collection_list.[N].template_group_list.[N].name
    string    Template group name<br/>
  template_group_collection_list.[N].template_group_list.[N].status
    string    Default or not <br/>
  template_group_collection_list.[N].template_group_list.[N].type
    string    Template group type<br/>
  template_group_collection_list.[N].template_group_list.[N].auto_encrypt
    integer    Whether to automatically encrypt a file
    
    Possible values:
    - 0: not encrypted
    - 1: encrypted
    
    Default value: 0
    
    A file must be encrypted and transcoded at the same time. When encryption is required, the transcoding parameter cannot be empty and the output file must be in HLS format.
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.quality
    string    Image quality
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.width
    integer    Video width
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.height
    integer    Video height
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.bitrate
    integer    Bitrate
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].video.frame_rate
    integer    Frame rate (in FPS), which defaults to 1 indicating adaptive frame rate.
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].audio.sample_rate
    integer    Audio sampling rate. Possible values:
    - 1: AUDIO_SAMPLE_AUTO
    - 2: AUDIO_SAMPLE_22050
    - 3: AUDIO_SAMPLE_32000
    - 4: AUDIO_SAMPLE_44100
    - 5: AUDIO_SAMPLE_48000
    - 6: AUDIO_SAMPLE_96000
    
    The default value is 1.
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].audio.bitrate
    integer    Audio bitrate, in kbit/s
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].audio.channels
    integer    Number of audio channels. Possible values:
    - 1: AUDIO_CHANNELS_1
    - 2: AUDIO_CHANNELS_2
  template_group_collection_list.[N].template_group_list.[N].quality_info_list.[N].format
    string    Format
  template_group_collection_list.[N].template_group_list.[N].watermark_template_ids.[N]
    array<string>    ID array of the bound watermark template group<br/>
  template_group_collection_list.[N].template_group_list.[N].description
    string    Template description<br/>
  template_group_collection_list.[N].template_group_list.[N].common.pvc
    string    High definition low code switch
  template_group_collection_list.[N].template_group_list.[N].common.pvc_version
    string    High definition low code version
  template_group_collection_list.[N].template_group_list.[N].common.video_codec
    string    Video encoding format
  template_group_collection_list.[N].template_group_list.[N].common.audio_codec
    string    Audio encoding format. Possible values:
    - 1: AUDIO_CODECTYPE_AAC
    - 2: AUDIO_CODECTYPE_HEAAC1
    - 3: AUDIO_CODECTYPE_HEAAC2
    - 4: AUDIO_CODECTYPE_MP3
    
    The default value is 1.
  template_group_collection_list.[N].template_group_list.[N].common.hls_interval
    integer    Segment file duration, which defaults to 5 seconds
  total
    integer    Total number of records <br/>
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "template_group_collection_list": [
    {
      "group_collection_id": "9751249d25f14587b212544d6fd8dcf8",
      "name": "test",
      "template_group_list": [
        {
          "auto_encrypt": 0,
          "common": {
            "audio_codec": "AAC",
            "hls_interval": 0,
            "pvc": null,
            "pvc_version": null,
            "video_codec": null
          },
          "description": null,
          "group_id": "9751249d25f14587b212544d6fd8dcf8",
          "name": "test112",
          "quality_info_list": [
            {
              "audio": null,
              "format": "UNKNOW",
              "video": {
                "bitrate": 0,
                "frame_rate": 0,
                "height": 0,
                "quality": "UNKNOW",
                "width": 0
              }
            }
          ],
          "status": "0",
          "type": "custom_template_group",
          "watermark_template_ids": null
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
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
