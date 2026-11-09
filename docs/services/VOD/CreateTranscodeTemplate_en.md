# CreateTranscodeTemplate

Customizes a transcoding template

- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v2/{{project_id}}/asset/template/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --common.format
    required    string    body    Format<br/>
  --name
    required    string    body    Template group name<br/>
  --additional_manifests.[N].manifest_name_modifier
    optional    string    body    Index suffix, which can contain only digits, letters, underscores (_), and hyphens (-).
  --additional_manifests.[N].selected_outputs.[N]
    optional    array<string>    body    Stream names.A maximum of nine streams are allowed.
  --common.adaptation
    optional    string    body    SHORT: adaptive width<br/>
    LONG: adaptive height<br/>
    NONE: adaptive width and height<br/>
  --common.audio_codec
    optional    string    body    Audio encoding format<br/>
    AAC: AAC format (default)<br/>
    HEAAC1: HEAAC1 format<br/>
    HEAAC2: HEAAC2 format<br/>
    MP3: MP3 format<br/>
  --common.hls_audio_separate
    optional    boolean    body    Whether the transcoded audio is stored independently.<br/>
  --common.hls_interval
    optional    integer    body    Segment file duration, which defaults to 5 seconds<br/>
  --common.hls_segment_type
    optional    string    body    Encapsulation format of fragments. Currently, TS and FMP4 are supported. The default format is TS.<br/>
  --common.is_black_cut
    optional    boolean    body    Whether to enable black bar removal<br/>
  --common.max_iframes_interval
    optional    integer    body    Maximum interval between I frames, value range: [2, 10]. The default value is 5, unit: seconds.<br/>
  --common.preset
    optional    integer    body    Encoding quality level, value range: [0, 2]. The value 0 indicates the default mode, the value 1 indicates that the transcoding efficiency takes precedence, the value 2 indicates that the transcoding quality takes precedence.<br/>
  --common.pvc
    optional    boolean    body    High definition low code switch<br/>
  --common.upsample
    optional    boolean    body    Upsampling<br/>
  --common.video_codec
    optional    string    body    Video encoding format<br/>
  --description
    optional    string    body    Template description<br/>
  --is_auto_encrypt
    optional    boolean    body    Whether to enable encryption
  --is_default
    optional    boolean    body    Whether to set a default transcoding template<br/>
  --quality_info_list.[N].audio.bitrate
    optional    integer    body    Audio bitrate, in kbit/s<br/>
  --quality_info_list.[N].audio.channels
    optional    string    body    Number of audio channels. Possible values are:<br/>
    AUDIO_CHANNELS_1: mono<br/>
    AUDIO_CHANNELS_2: stereo<br/>
    AUDIO_CHANNELS_5_1: 5.1 audio channel<br/>
  --quality_info_list.[N].audio.sample_rate
    optional    string    body    Audio sampling rate. Possible values are:<br/>
    AUDIO_SAMPLE_AUTO (default),
    AUDIO_SAMPLE_22050: 22050 Hz<br/>
    AUDIO_SAMPLE_32000: 32000 Hz<br/>
    AUDIO_SAMPLE_44100: 44100 Hz<br/>
    AUDIO_SAMPLE_48000: 48000 Hz<br/>
    AUDIO_SAMPLE_96000: 96000 Hz<br/>
  --quality_info_list.[N].video.bitrate
    optional    integer    body    Bitrate, in kbit/s<br/>
  --quality_info_list.[N].video.frame_rate
    optional    integer    body    Frame rate (in FPS), which defaults to 0 indicating adaptive frame rate.<br/>
  --quality_info_list.[N].video.height
    optional    integer    body    Video height<br/>
  --quality_info_list.[N].video.quality
    optional    string    body    Image quality <br/>
    The default 4K resolution is 3840 x 2160 and the bitrate is 8000 kbit/s.
    The default 2K resolution is 2560 x 1440 and the bitrate is 7000 kbit/s.
    The default FULL_HD resolution is 1920 x 1080 and the bitrate is 3000 kbit/s.
    The default HD resolution is 1280 x 720 and the bitrate is 1000 kbit/s.
    The default SD resolution is 854 x 480 and the bitrate is 600 kbit/s.
    The default FLUENT resolution is 480 x 270 and the bitrate is 300 kbit/s.
  --quality_info_list.[N].video.stream_name
    optional    string    body    Stream name, which can contain only digits, letters, underscores (_), and hyphens (-).
    If the stream name is not specified, a stream name is generated in the **video_stream_l**{*index*} format.
  --quality_info_list.[N].video.width
    optional    integer    body    Video width<br/>
  --watermark_template_ids.[N]
    optional    array<string>    body    ID array of the bound watermark template group<br/>
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD CreateTranscodeTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD CreateTranscodeTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "additional_manifests": [
      {
        "manifest_name_modifier": "string",
        "selected_outputs": [
          {}
        ]
      }
    ],
    "common": {
      "adaptation": "SHORT",
      "audio_codec": "AAC",
      "format": "MP4",
      "hls_audio_separate": true,
      "hls_interval": 0,
      "hls_segment_type": "TS",
      "is_black_cut": true,
      "max_iframes_interval": 0,
      "preset": 0,
      "pvc": true,
      "upsample": true,
      "video_codec": "H264"
    },
    "description": "string",
    "is_auto_encrypt": true,
    "is_default": true,
    "name": "string",
    "quality_info_list": [
      {
        "audio": {
          "bitrate": 0,
          "channels": "AUDIO_CHANNELS_1",
          "sample_rate": "AUDIO_SAMPLE_AUTO"
        },
        "video": {
          "bitrate": 0,
          "frame_rate": 0,
          "height": 0,
          "quality": "FULL_HD",
          "stream_name": "string",
          "width": 0
        }
      }
    ],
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
hcloud VOD CreateTranscodeTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  group_id
    string    Template group ID<br/>
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "group_id": "string"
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
