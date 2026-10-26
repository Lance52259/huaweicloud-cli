# ListTranscodeTemplate

Queries transcoding templates

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v2/{{project_id}}/asset/template/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --group_id
    optional    string    query    Template ID.
  --is_default
    optional    boolean    query    Default or not
  --limit
    optional    integer    query    Number of records on each page. The value defaults to 10 and ranges from 1 to 100. This parameter is invalid when **group_id** is specified. <br/>
  --offset
    optional    integer    query    Specifies the offset. Default value: 0. This parameter is invalid when **group_id** is specified. <br/>
  --query_string
    optional    string    query    Fuzzy search by template name and description. This parameter is invalid when **group_id** is specified. <br/>
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListTranscodeTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListTranscodeTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "is_default": true,
    "limit": 1,
    "offset": 1,
    "query_string": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListTranscodeTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  template_group_list.[N].group_id
    string    Template group ID<br/>
  template_group_list.[N].name
    string    Template group name<br/>
  template_group_list.[N].is_default
    boolean    Whether to set a default transcoding template<br/>
  template_group_list.[N].type
    string    Template group type<br/>
  template_group_list.[N].is_auto_encrypt
    boolean    Whether to enable encryption
  template_group_list.[N].additional_manifests.[N].manifest_name_modifier
    string    Index suffix, which can contain only digits, letters, underscores (_), and hyphens (-).
  template_group_list.[N].additional_manifests.[N].selected_outputs.[N]
    array<string>    Stream names.A maximum of nine streams are allowed.
  template_group_list.[N].quality_info_list.[N].video.stream_name
    string    Stream name, which can contain only digits, letters, underscores (_), and hyphens (-).
    If the stream name is not specified, a stream name is generated in the **video_stream_l**{*index*} format.
  template_group_list.[N].quality_info_list.[N].video.quality
    string    Image quality <br/>
    The default 4K resolution is 3840 x 2160 and the bitrate is 8000 kbit/s.
    The default 2K resolution is 2560 x 1440 and the bitrate is 7000 kbit/s.
    The default FULL_HD resolution is 1920 x 1080 and the bitrate is 3000 kbit/s.
    The default HD resolution is 1280 x 720 and the bitrate is 1000 kbit/s.
    The default SD resolution is 854 x 480 and the bitrate is 600 kbit/s.
    The default FLUENT resolution is 480 x 270 and the bitrate is 300 kbit/s.
  template_group_list.[N].quality_info_list.[N].video.width
    integer    Video width<br/>
  template_group_list.[N].quality_info_list.[N].video.height
    integer    Video height<br/>
  template_group_list.[N].quality_info_list.[N].video.bitrate
    integer    Bitrate, in kbit/s<br/>
  template_group_list.[N].quality_info_list.[N].video.frame_rate
    integer    Frame rate (in FPS), which defaults to 0 indicating adaptive frame rate.<br/>
  template_group_list.[N].quality_info_list.[N].audio.sample_rate
    string    Audio sampling rate. Possible values are:<br/>
    AUDIO_SAMPLE_AUTO (default),
    AUDIO_SAMPLE_22050: 22050 Hz<br/>
    AUDIO_SAMPLE_32000: 32000 Hz<br/>
    AUDIO_SAMPLE_44100: 44100 Hz<br/>
    AUDIO_SAMPLE_48000: 48000 Hz<br/>
    AUDIO_SAMPLE_96000: 96000 Hz<br/>
  template_group_list.[N].quality_info_list.[N].audio.bitrate
    integer    Audio bitrate, in kbit/s<br/>
  template_group_list.[N].quality_info_list.[N].audio.channels
    string    Number of audio channels. Possible values are:<br/>
    AUDIO_CHANNELS_1: mono<br/>
    AUDIO_CHANNELS_2: stereo<br/>
    AUDIO_CHANNELS_5_1: 5.1 audio channel<br/>
  template_group_list.[N].watermark_template_ids.[N]
    array<string>    ID array of the bound watermark template group<br/>
  template_group_list.[N].description
    string    Template description<br/>
  template_group_list.[N].common.pvc
    boolean    High definition low code switch<br/>
  template_group_list.[N].common.video_codec
    string    Video encoding format<br/>
  template_group_list.[N].common.audio_codec
    string    Audio encoding format<br/>
    AAC: AAC format (default)<br/>
    HEAAC1: HEAAC1 format<br/>
    HEAAC2: HEAAC2 format<br/>
    MP3: MP3 format<br/>
  template_group_list.[N].common.is_black_cut
    boolean    Whether to enable black bar removal<br/>
  template_group_list.[N].common.format
    string    Format<br/>
  template_group_list.[N].common.hls_interval
    integer    Segment file duration, which defaults to 5 seconds<br/>
  template_group_list.[N].common.upsample
    boolean    Upsampling<br/>
  template_group_list.[N].common.adaptation
    string    SHORT: adaptive width<br/>
    LONG: adaptive height<br/>
    NONE: adaptive width and height<br/>
  template_group_list.[N].common.preset
    integer    Encoding quality level, value range: [0, 2]. The value 0 indicates the default mode, the value 1 indicates that the transcoding efficiency takes precedence, the value 2 indicates that the transcoding quality takes precedence.<br/>
  template_group_list.[N].common.max_iframes_interval
    integer    Maximum interval between I frames, value range: [2, 10]. The default value is 5, unit: seconds.<br/>
  template_group_list.[N].common.hls_audio_separate
    boolean    Whether the transcoded audio is stored independently.<br/>
  template_group_list.[N].common.hls_segment_type
    string    Encapsulation format of fragments. Currently, TS and FMP4 are supported. The default format is TS.<br/>
  total
    integer    Total number of records <br/>
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "template_group_list": [
    {
      "common": {
        "adaptation": "NONE",
        "audio_codec": "AAC",
        "hls_interval": 0,
        "is_black_cut": false,
        "pvc": false,
        "upsample": false,
        "video_codec": null
      },
      "description": null,
      "group_id": "9751249d25f14587b212544d6fd8dcf8",
      "is_auto_encrypt": false,
      "is_default": false,
      "name": "non_transcoding_template_group",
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
      "type": "non_transcoding_template_group",
      "watermark_template_ids": null
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
