# ListTemplate

This API is used to query one or more custom transcoding templates. You can query one or more templates by ID or page number.


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/template/transcodings`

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
  --page
    optional    integer    query    Page number. If **task_id** is specified, this parameter is invalid.
    
     Default value: **0**.
  --size
    optional    integer    query    Number of records on each page. If **template_id** is specified, this parameter is invalid. The value ranges from 1 to 100.
  --template_id
    optional    array<integer>    query    ID of a transcoding template. A maximum of 10 transcoding template IDs can be queried at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "template_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  template_array.[N].template_id
    integer    ID of each queried transcoding template
  template_array.[N].template.template_name
    string    Name of a transcoding template
  template_array.[N].template.tenant_id
    string    example
  template_array.[N].template.video.output_policy
    string    Output policy.
    
    
     Possible values:
    
     - discard
    
     - transcode
    
    
     >-
     If **output_policy** is set to **discard** in video parameters and **transcode** in audio parameters, only audio is output.
    
     >-
     If **output_policy** is set to **transcode** in video parameters and **discard** in audio parameters, only video is output.
    
     >- **output_policy** cannot be set to **discard** in video and audio parameters at the same time.
    
     >- If **output_policy** is set to **transcode** in video and video parameters at the same time, video and video are output.
  template_array.[N].template.video.codec
    integer    Video codec.
    
     Possible values are:
     - 1: H.264
     - 2: H.265
  template_array.[N].template.video.bitrate
    integer    Average output bitrate.
    
     Its value is **0** or an integer ranging from 40 to 30,000.
    
     Unit: kbit/s
    
     If this parameter is set to **0**, the average output bitrate is an adaptive value.
  template_array.[N].template.video.profile
    integer    Encoding profile. The recommended value is **3**.
    
     Possible values are:
     - **1**: VIDEO_PROFILE_H264_BASE
     - **2**: VIDEO_PROFILE_H264_MAIN
     - **3**: VIDEO_PROFILE_H264_HIGH
     - **4**: VIDEO_PROFILE_H265_MAIN
  template_array.[N].template.video.level
    integer    Encoding level.
    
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
  template_array.[N].template.video.preset
    integer    Encoding quality.
    
    Possible values are:
    - 1: VIDEO_PRESET_SPEED
    - 3: VIDEO_PRESET_HIGHQUALITY
    - 4: VIDEO_PRESET_QUALITY
    - 5: VIDEO_PRESET_BALANCE
  template_array.[N].template.video.ref_frames_count
    integer    Maximum reference frames.
    
     Value range:
    
     - H.264: 1 to 8.
     - H.265: The value is fixed at 4.
    
     Unit: frame
  template_array.[N].template.video.max_iframes_interval
    integer    Maximum I-frame interval.
    
     The value ranges from 2 to 10.
    
     Default value: **5**
    
     Unit: second
  template_array.[N].template.video.bframes_count
    integer    Maximum number of B-frames.
    
     Value range:
     - H.264: 0 to 7. The default value is **4**.
     - H.265: 0 to 7. The default value is **7**.
    
     Unit: frame
  template_array.[N].template.video.frame_rate
    integer    Frame rate.
    
     Its value is 0 or an integer ranging from 5 to 30.
    
     Unit: FPS
    
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  template_array.[N].template.video.sync_timestamp
    boolean    Whether to adjust the timestamp when the frame rate is reduced.
    
     Possible values:
     false: Do not adjust the timestamp.
     true: Re-calculate the timestamp based on the configured frame rate.
  template_array.[N].template.video.width
    integer    Video width.
    
     The value can be:
     - 0 or a multiple of 2 from 32 to 4,096 for H.264.
     - 0 or a multiple of 4 from 160 to 4,096 for H.265.
    
     Unit: pixel
    
     Note: If this parameter is set to 0, the video width is an adaptive value.
  template_array.[N].template.video.height
    integer    Video height.
    
     - The value is 0 or a multiple of 2 from 32 to 2,880 for H.264.
     - The value is 0 or a multiple of 4 from 96 to 2,880 for H.265.
    
     Unit: pixel
    
     Note: If this parameter is set to 0, the video height is an adaptive value.
  template_array.[N].template.video.aspect_ratio
    integer    Aspect ratio.
    
     Possible values are:
     - **0**: aspect ratio of the input video
     - **1**: 16:9 (with black bars)
     - **2**: 18:9 (without black bars)
  template_array.[N].template.video.black_cut
    integer    Whether to enable black bar removal.
    
     Possible values are:
     - 0: Disable black bar removal.
     - 1: Enable black bar removal and low-complexity algorithms for long videos (>5 minutes).
     - 2: Enable black bar removal and high-complexity algorithms for short videos (≤5 minutes).
  template_array.[N].template.video.GOP_structure
    boolean    GOP type. Possible values are:
     - **0**: closed GOP (default value)
     - **1**: open GOP
  template_array.[N].template.video.sr_factor
    string    SR scale factor. The value is 2.
  template_array.[N].template.video.stream_name
    string    stream name
  template_array.[N].template.audio.output_policy
    string    Output policy.
    
    
     Possible values:
    
     - discard
    
     - transcode
    
    
     >-
     If **output_policy** is set to **discard** in video parameters and **transcode** in audio parameters, only audio is output.
    
     >-
     If **output_policy** is set to **transcode** in video parameters and **discard** in audio parameters, only video is output.
    
     >- **output_policy** cannot be set to **discard** in video and audio parameters at the same time.
    
     >- If **output_policy** is set to **transcode** in video and video parameters at the same time, video and video are output.
  template_array.[N].template.audio.codec
    integer    Audio codec.
    
     Possible values are:
     - 1: AAC
     - 2: HEAAC1
     - 3: HEAAC2
     - 4: MP3
  template_array.[N].template.audio.sample_rate
    integer    Audio sampling rate.
    
     Possible values are:
     - 1: AUDIO_SAMPLE_AUTO
     - 2: AUDIO_SAMPLE_22050 (22,050 Hz)
     - 3: AUDIO_SAMPLE_32000 (32,000 Hz)
     - 4: AUDIO_SAMPLE_44100 (44,100 Hz)
     - 5: AUDIO_SAMPLE_48000 (48,000 Hz)
     - 6: AUDIO_SAMPLE_96000 (96,000 Hz)
  template_array.[N].template.audio.bitrate
    integer    Audio bitrate.
    
     The value is 0 or ranges from 8 to 1,000.
    
     Unit: kbit/s
  template_array.[N].template.audio.channels
    integer    Number of audio channels.
    
     Possible values are:
     - 1: AUDIO_CHANNELS_1
     - 2: AUDIO_CHANNELS_2
     - 6: AUDIO_CHANNELS_5_1
  template_array.[N].template.common.QDS
    boolean    Whether to enable QDS.
     0: disabled (default option)
     1: enabled
  template_array.[N].template.common.PVC
    boolean    Whether to enable low bitrate HD.
     Possible values are:
     - false: disabled.
     - true: enabled.
    
     Default value: false
  template_array.[N].template.common.PVC_version
    string    PVC version. This parameter is used only when PVC is enabled.
     2.0_normal: Perceptual coding 2.0 (bitrate reduced by 30% to 40%)
     2.0_high: Perceptual coding 2.0 and image enhancement
  template_array.[N].template.common.PVC_strength
    string    Perceptual strength. This parameter is used only when PVC is enabled. The default value is 100.
     100: The subjective quality remains unchanged.
     70: The subjective quality decreases.
  template_array.[N].template.common.hls_interval
    integer    HLS segment duration. This parameter is used only when pack_type is set to 1 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  template_array.[N].template.common.dash_interval
    integer    Dash segment duration. This parameter is used only when pack_type is set to 2 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  template_array.[N].template.common.pack_type
    integer    Packaging type.
    
     Possible values are:
     - 1: HLS
     - 2: DASH
     - 3: HLS+DASH
     - 4: MP4
     - 5: MP3
     - 6: ADTS
     > If pack_type is set to 5 or 6, do not set video parameters.
  template_array.[N].error.code
    string    Error code
  template_array.[N].error.msg
    string    Error description
  total
    integer    Total number of transcoding templates
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "template_array": [
    {
      "template": {
        "audio": {
          "bitrate": 0,
          "channels": 2,
          "codec": 1,
          "output_policy": "transcode",
          "sample_rate": 1
        },
        "common": {
          "PVC": false,
          "PVC_strength": 100,
          "PVC_version": null,
          "QDS": false,
          "dash_interval": 5,
          "hls_interval": 5,
          "pack_type": 1
        },
        "template_name": "test_template",
        "tenant_id": "05aad1833a000f042fd6c001abb9824b",
        "video": {
          "GOP_structure": false,
          "bframes_count": 4,
          "bitrate": 0,
          "codec": 1,
          "frame_rate": 0,
          "height": 0,
          "level": 15,
          "max_iframes_interval": 5,
          "output_policy": "transcode",
          "preset": 3,
          "profile": 3,
          "sr_factor": null,
          "sync_timestamp": false,
          "width": 0
        }
      },
      "template_id": 80985
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MPC.10212",
  "error_msg": "Operation failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
