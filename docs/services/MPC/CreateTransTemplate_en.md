# CreateTransTemplate

This API is used to create a transcoding template.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/template/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --x-vod-projectId
    optional    string    header    example
  --common.pack_type
    required    integer    body    Packaging type.
    
     Possible values are:
     - 1: HLS
     - 2: DASH
     - 3: HLS+DASH
     - 4: MP4
     - 5: MP3
     - 6: ADTS
     > If pack_type is set to 5 or 6, do not set video parameters.
  --template_name
    required    string    body    Name of a transcoding template
  --audio.bitrate
    optional    integer    body    Audio bitrate.
    
     The value is 0 or ranges from 8 to 1,000.
    
     Unit: kbit/s
  --audio.channels
    optional    integer    body    Number of audio channels.
    
     Possible values are:
     - 1: AUDIO_CHANNELS_1
     - 2: AUDIO_CHANNELS_2
     - 6: AUDIO_CHANNELS_5_1
  --audio.codec
    optional    integer    body    Audio codec.
    
     Possible values are:
     - 1: AAC
     - 2: HEAAC1
     - 3: HEAAC2
     - 4: MP3
  --audio.output_policy
    optional    string    body    Output policy.
    
    
     Possible values:
    
     - discard
    
     - transcode
    
    
     >-
     If **output_policy** is set to **discard** in video parameters and **transcode** in audio parameters, only audio is output.
    
     >-
     If **output_policy** is set to **transcode** in video parameters and **discard** in audio parameters, only video is output.
    
     >- **output_policy** cannot be set to **discard** in video and audio parameters at the same time.
    
     >- If **output_policy** is set to **transcode** in video and video parameters at the same time, video and video are output.
  --audio.sample_rate
    optional    integer    body    Audio sampling rate.
    
     Possible values are:
     - 1: AUDIO_SAMPLE_AUTO
     - 2: AUDIO_SAMPLE_22050 (22,050 Hz)
     - 3: AUDIO_SAMPLE_32000 (32,000 Hz)
     - 4: AUDIO_SAMPLE_44100 (44,100 Hz)
     - 5: AUDIO_SAMPLE_48000 (48,000 Hz)
     - 6: AUDIO_SAMPLE_96000 (96,000 Hz)
  --common.PVC
    optional    boolean    body    Whether to enable low bitrate HD.
     Possible values are:
     - false: disabled.
     - true: enabled.
    
     Default value: false
  --common.PVC_strength
    optional    string    body    Perceptual strength. This parameter is used only when PVC is enabled. The default value is 100.
     100: The subjective quality remains unchanged.
     70: The subjective quality decreases.
  --common.PVC_version
    optional    string    body    PVC version. This parameter is used only when PVC is enabled.
     2.0_normal: Perceptual coding 2.0 (bitrate reduced by 30% to 40%)
     2.0_high: Perceptual coding 2.0 and image enhancement
  --common.QDS
    optional    boolean    body    Whether to enable QDS.
     0: disabled (default option)
     1: enabled
  --common.dash_interval
    optional    integer    body    Dash segment duration. This parameter is used only when pack_type is set to 2 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --common.hls_interval
    optional    integer    body    HLS segment duration. This parameter is used only when pack_type is set to 1 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --tenant_id
    optional    string    body    example
  --video.GOP_structure
    optional    boolean    body    GOP type. Possible values are:
     - **0**: closed GOP (default value)
     - **1**: open GOP
  --video.aspect_ratio
    optional    integer    body    Aspect ratio.
    
     Possible values are:
     - **0**: aspect ratio of the input video
     - **1**: 16:9 (with black bars)
     - **2**: 18:9 (without black bars)
  --video.bframes_count
    optional    integer    body    Maximum number of B-frames.
    
     Value range:
     - H.264: 0 to 7. The default value is **4**.
     - H.265: 0 to 7. The default value is **7**.
    
     Unit: frame
  --video.bitrate
    optional    integer    body    Average output bitrate.
    
     Its value is **0** or an integer ranging from 40 to 30,000.
    
     Unit: kbit/s
    
     If this parameter is set to **0**, the average output bitrate is an adaptive value.
  --video.black_cut
    optional    integer    body    Whether to enable black bar removal.
    
     Possible values are:
     - 0: Disable black bar removal.
     - 1: Enable black bar removal and low-complexity algorithms for long videos (>5 minutes).
     - 2: Enable black bar removal and high-complexity algorithms for short videos (≤5 minutes).
  --video.codec
    optional    integer    body    Video codec.
    
     Possible values are:
     - 1: H.264
     - 2: H.265
  --video.frame_rate
    optional    integer    body    Frame rate.
    
     Its value is 0 or an integer ranging from 5 to 30.
    
     Unit: FPS
    
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --video.height
    optional    integer    body    Video height.
    
     - The value is 0 or a multiple of 2 from 32 to 2,880 for H.264.
     - The value is 0 or a multiple of 4 from 96 to 2,880 for H.265.
    
     Unit: pixel
    
     Note: If this parameter is set to 0, the video height is an adaptive value.
  --video.level
    optional    integer    body    Encoding level.
    
     Possible values are:
     - 1: VIDEO_LEVEL_1_0
     - 2: VIDEO_LEVEL_1_1
     - 3: VIDEO_LEVEL_1_2
     - 4: VIDEO_LEVEL_1_3
     - 5: VIDEO_LEVEL_2_0
     - 6: VIDEO_LEVEL_2_1
     - 7: VIDEO_LEVEL_2_2
     - 8: VIDEO_LEVEL_3_0
     - 9: VIDEO_LEVEL_3_1
     - 10: VIDEO_LEVEL_3_2
     - 11: VIDEO_LEVEL_4_0
     - 12: VIDEO_LEVEL_4_1
     - 13: VIDEO_LEVEL_4_2
     - 14: VIDEO_LEVEL_5_0
     - 15: VIDEO_LEVEL_5_1
    
     Default value: 15
  --video.max_iframes_interval
    optional    integer    body    Maximum I-frame interval.
    
     The value ranges from 2 to 10.
    
     Default value: **5**
    
     Unit: second
  --video.output_policy
    optional    string    body    Output policy.
    
    
     Possible values:
    
     - discard
    
     - transcode
    
    
     >-
     If **output_policy** is set to **discard** in video parameters and **transcode** in audio parameters, only audio is output.
    
     >-
     If **output_policy** is set to **transcode** in video parameters and **discard** in audio parameters, only video is output.
    
     >- **output_policy** cannot be set to **discard** in video and audio parameters at the same time.
    
     >- If **output_policy** is set to **transcode** in video and video parameters at the same time, video and video are output.
  --video.preset
    optional    integer    body    Encoding quality.
    
    Possible values are:
    - 1: VIDEO_PRESET_SPEED
    - 3: VIDEO_PRESET_HIGHQUALITY
    - 4: VIDEO_PRESET_QUALITY
    - 5: VIDEO_PRESET_BALANCE
  --video.profile
    optional    integer    body    Encoding profile. The recommended value is **3**.
    
     Possible values are:
     - **1**: VIDEO_PROFILE_H264_BASE
     - **2**: VIDEO_PROFILE_H264_MAIN
     - **3**: VIDEO_PROFILE_H264_HIGH
     - **4**: VIDEO_PROFILE_H265_MAIN
  --video.ref_frames_count
    optional    integer    body    Maximum reference frames.
    
     Value range:
    
     - H.264: 1 to 8.
     - H.265: The value is fixed at 4.
    
     Unit: frame
  --video.sr_factor
    optional    string    body    SR scale factor. The value is 2.
  --video.stream_name
    optional    string    body    stream name
  --video.sync_timestamp
    optional    boolean    body    Whether to adjust the timestamp when the frame rate is reduced.
    
     Possible values:
     false: Do not adjust the timestamp.
     true: Re-calculate the timestamp based on the configured frame rate.
  --video.width
    optional    integer    body    Video width.
    
     The value can be:
     - 0 or a multiple of 2 from 32 to 4,096 for H.264.
     - 0 or a multiple of 4 from 160 to 4,096 for H.265.
    
     Unit: pixel
    
     Note: If this parameter is set to 0, the video width is an adaptive value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateTransTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateTransTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "audio": {
      "bitrate": 0,
      "channels": 0,
      "codec": 0,
      "output_policy": "transcode",
      "sample_rate": 0
    },
    "common": {
      "PVC": true,
      "PVC_strength": "string",
      "PVC_version": "string",
      "QDS": true,
      "dash_interval": 0,
      "hls_interval": 0,
      "pack_type": 0
    },
    "template_name": "string",
    "tenant_id": "string",
    "video": {
      "GOP_structure": true,
      "aspect_ratio": 0,
      "bframes_count": 0,
      "bitrate": 0,
      "black_cut": 0,
      "codec": 0,
      "frame_rate": 0,
      "height": 0,
      "level": 0,
      "max_iframes_interval": 0,
      "output_policy": "transcode",
      "preset": 0,
      "profile": 0,
      "ref_frames_count": 0,
      "sr_factor": "string",
      "stream_name": "string",
      "sync_timestamp": true,
      "width": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateTransTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  template_id
    integer    ID of a custom transcoding template.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "template_id": 2000211
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
