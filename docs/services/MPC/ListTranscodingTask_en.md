# ListTranscodingTask

This API is used to query one or more transcoding tasks.


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/transcodings`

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
  --x-language
    optional    string    header    Client language.
  --end_time
    optional    string    query    End time.
    
     If **task_id** is specified, this parameter is invalid. Its format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  --page
    optional    integer    query    Page number. If **task_id** is specified, this parameter is invalid.
    
     Default value: **0**.
  --size
    optional    integer    query    Number of records on each page. If **task_id** is specified, this parameter is invalid.
    
     The value ranges from 1 to 100.
    
     Default value: **10**
  --start_time
    optional    string    query    Start time.
    
     If **task_id** is specified, this parameter is invalid. Its format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  --status
    optional    string    query    Task status.
    
     Possible values are:
     - WAITING: queuing
     - TRANSCODING: running
     - SUCCEEDED: completed
     - FAILED: failed
     - CANCELED: deleted
     - NEED_TO_BE_AUDIT: pending review
  --task_id
    optional    array<integer>    query    Task ID. A maximum of 10 transcoding task IDs can be queried at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListTranscodingTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListTranscodingTask --skeleton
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
    "page": 1,
    "size": 1,
    "start_time": "value",
    "status": "value",
    "task_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListTranscodingTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_array.[N].task_id
    string    Task ID
  task_array.[N].status
    string    Task status
  task_array.[N].progress
    integer    Percentage of the task execution progress. Value range: [0, 100].
  task_array.[N].create_time
    string    Task start time
  task_array.[N].end_time
    string    Task end time
  task_array.[N].trans_template_id.[N]
    array<integer>    ID of transcoding templates
  task_array.[N].input.bucket
    string    OBS bucket name
  task_array.[N].input.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].input.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].input.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].output.bucket
    string    OBS bucket name
  task_array.[N].output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].output_file_name.[N]
    array<string>    Name of the output file. The value is of the array type and may contain multiple names, including snapshot names.
  task_array.[N].user_data
    string    Custom user data
  task_array.[N].error_code
    string    Status code of a transcoding task
  task_array.[N].description
    string    Task description. If an error occurs in a transcoding task, this field indicates the error cause.
  task_array.[N].tips
    string    Message displayed if the audio sampling rate is too low
  task_array.[N].transcode_detail.multitask_info.[N].template_id
    integer    Template ID
  task_array.[N].transcode_detail.multitask_info.[N].error.error_code
    string    Error code
  task_array.[N].transcode_detail.multitask_info.[N].error.error_msg
    string    Error description
  task_array.[N].transcode_detail.multitask_info.[N].output_file.duration
    integer    File duration, in seconds
  task_array.[N].transcode_detail.multitask_info.[N].output_file.duration_ms
    integer    File duration, in milliseconds
  task_array.[N].transcode_detail.multitask_info.[N].output_file.format
    string    File format
  task_array.[N].transcode_detail.multitask_info.[N].output_file.size
    integer    File size
  task_array.[N].transcode_detail.multitask_info.[N].output_file.manifest_name
    string    Independent MPD index file name
  task_array.[N].transcode_detail.multitask_info.[N].output_file.md5
    string    The MD5 value of the video.
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.width
    integer    Video width
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.height
    integer    Video height
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.bitrate
    integer    Video bitrate, in kbit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.bitrate_bps
    integer    Video bitrate, in bit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.frame_rate
    integer    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.codec
    string    Video codec
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.dynamic_range
    string    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.peak_bitrate
    integer    -
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.duration
    string    Video stream duration.unit:Second
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.rotate
    number    The angle to choose when shooting video.unit:degree
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].language
    string    Audio track language.
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].codec
    string    Audio codec
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].sample
    integer    Audio sampling rate
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].channels
    integer    Number of audio channels
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].sky_switch
    integer    Whether up-firing audio is enabled.
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].bitrate
    integer    Audio bitrate, in kbit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].bitrate_bps
    integer    Audio bitrate, in bit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].volume_adjust
    string    -
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].volume
    string    -
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].file_size
    integer    -
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].duration
    string    Video stream duration.unit:Second
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].embed_video
    integer    -
  task_array.[N].transcode_detail.input_file.duration
    integer    File duration, in seconds
  task_array.[N].transcode_detail.input_file.duration_ms
    integer    File duration, in milliseconds
  task_array.[N].transcode_detail.input_file.format
    string    File format
  task_array.[N].transcode_detail.input_file.size
    integer    File size
  task_array.[N].transcode_detail.input_file.manifest_name
    string    Independent MPD index file name
  task_array.[N].transcode_detail.input_file.md5
    string    The MD5 value of the video.
  task_array.[N].transcode_detail.input_file.video_info.width
    integer    Video width
  task_array.[N].transcode_detail.input_file.video_info.height
    integer    Video height
  task_array.[N].transcode_detail.input_file.video_info.bitrate
    integer    Video bitrate, in kbit/s
  task_array.[N].transcode_detail.input_file.video_info.bitrate_bps
    integer    Video bitrate, in bit/s
  task_array.[N].transcode_detail.input_file.video_info.frame_rate
    integer    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  task_array.[N].transcode_detail.input_file.video_info.codec
    string    Video codec
  task_array.[N].transcode_detail.input_file.video_info.dynamic_range
    string    Dynamic range type of an input file.
    
     Possible values are:
     - SDR
     - HDR10
     - CUVA_HDR
  task_array.[N].transcode_detail.input_file.video_info.peak_bitrate
    integer    -
  task_array.[N].transcode_detail.input_file.video_info.duration
    string    Video stream duration.unit:Second
  task_array.[N].transcode_detail.input_file.video_info.duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].transcode_detail.input_file.video_info.rotate
    number    The angle to choose when shooting video.unit:degree
  task_array.[N].transcode_detail.input_file.audio_info.[N].language
    string    Audio track language.
  task_array.[N].transcode_detail.input_file.audio_info.[N].codec
    string    Audio codec
  task_array.[N].transcode_detail.input_file.audio_info.[N].sample
    integer    Audio sampling rate
  task_array.[N].transcode_detail.input_file.audio_info.[N].channels
    integer    Number of audio channels
  task_array.[N].transcode_detail.input_file.audio_info.[N].sky_switch
    integer    Whether up-firing audio is enabled.
  task_array.[N].transcode_detail.input_file.audio_info.[N].bitrate
    integer    Audio bitrate, in kbit/s
  task_array.[N].transcode_detail.input_file.audio_info.[N].bitrate_bps
    integer    Audio bitrate, in bit/s
  task_array.[N].transcode_detail.input_file.audio_info.[N].volume_adjust
    string    -
  task_array.[N].transcode_detail.input_file.audio_info.[N].volume
    string    -
  task_array.[N].transcode_detail.input_file.audio_info.[N].file_size
    integer    -
  task_array.[N].transcode_detail.input_file.audio_info.[N].duration
    string    Video stream duration.unit:Second
  task_array.[N].transcode_detail.input_file.audio_info.[N].duration_ms
    string    Video stream duration.unit:millisecond
  task_array.[N].transcode_detail.input_file.audio_info.[N].embed_video
    integer    -
  task_array.[N].transcode_detail.replace_sub_index.[N]
    array<string>    Subindex file to be replaced
  task_array.[N].thumbnail_output.bucket
    string    OBS bucket name
  task_array.[N].thumbnail_output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].thumbnail_output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].thumbnail_output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].thumbnail_outputname
    string    Name of the snapshot package
  task_array.[N].pic_info.[N].pic_name
    string    Snapshot file name
  task_array.[N].thumbnails_info.[N].pic_info.[N].pic_name
    string    Snapshot file name
  task_array.[N].thumbnails_info.[N].output.bucket
    string    OBS bucket name
  task_array.[N].thumbnails_info.[N].output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].thumbnails_info.[N].output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].thumbnails_info.[N].output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].thumbnails_info.[N].output_name
    string    Name of the snapshot package
  task_array.[N].thumbnails_info.[N].template_id
    string    subtask id
  task_array.[N].image_sprite_info.[N].row_count
    integer    The number of rows in the small images of the Sprite sheet.
  task_array.[N].image_sprite_info.[N].column_count
    integer    The number of columns in the small images of the Sprite sheet.
  task_array.[N].image_sprite_info.[N].total_count
    integer    Number of small images in a Sprite sheet.
  task_array.[N].image_sprite_info.[N].width
    integer    Sprite image thumbnail width
  task_array.[N].image_sprite_info.[N].height
    integer    Sprite image thumbnail height
  task_array.[N].image_sprite_info.[N].output_image_name.[N]
    array<string>    The path of Sprite image
  task_array.[N].image_sprite_info.[N].output_webvtt_name
    string    The WebVtt file path showing the relationship between the position and time of the Sprite sheet graphs.
    
    WebVtt files indicate the time points corresponding to each small sprite sheet and their coordinate positions within the larger sprite sheet, and are generally used by media players for previewing.
  task_array.[N].image_sprite_info.[N].output.bucket
    string    OBS bucket name
  task_array.[N].image_sprite_info.[N].output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].image_sprite_info.[N].output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].image_sprite_info.[N].output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].image_sprite_info.[N].template_id
    string    subtask id
  task_array.[N].av_parameters.[N].video.output_policy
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
  task_array.[N].av_parameters.[N].video.codec
    integer    Video codec.
    
     Possible values are:
     - **1**: VIDEO_CODEC_H264
     - **2**: VIDEO_CODEC_H265
  task_array.[N].av_parameters.[N].video.crf
    object    Control factor of the constant video bit rate.
    
    Value range: [0, 51]
  task_array.[N].av_parameters.[N].video.max_bitrate
    integer    Maximum output bit rate, based on CRF, and set the max_bitrate field to enable CCRF.
    
    Its value is **0** or an integer ranging from 40 to 800,000.
    
    
    Unit: kbit/s
    
    This parameter is used when the CRF is used. 
    Set this parameter based on the average bit rate of the original video (generally 1.5 times).
  task_array.[N].av_parameters.[N].video.bitrate
    integer    Average output bitrate.
    
     Its value is **0** or an integer ranging from 40 to 50,000.
    
     Unit: kbit/s
    
     If this parameter is set to **0**, the average output bitrate is an adaptive value.
  task_array.[N].av_parameters.[N].video.buf_size
    integer    It is suggested to set the buffer size to match max_bitrate when using CCRF to avoid encoder buffer overflow
    
    Its value is **0** or an integer ranging from 40 to 80,000.
    
    Unit：kbit
  task_array.[N].av_parameters.[N].video.profile
    integer    Encoding profile.
    
     Possible values are:
     - 1: VIDEO_PROFILE_H264_BASE
     - 2: VIDEO_PROFILE_H264_MAIN
     - 3: VIDEO_PROFILE_H264_HIGH
     - 4: VIDEO_PROFILE_H265_MAIN
  task_array.[N].av_parameters.[N].video.level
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
     - 16: VIDEO_LEVEL_x_x
  task_array.[N].av_parameters.[N].video.preset
    integer    Encoding quality.
    
     Possible values are:
    - 1: VIDEO_PRESET_SPEED
    - 3: VIDEO_PRESET_HIGHQUALITY
    - 4: VIDEO_PRESET_QUALITY
    - 5: VIDEO_PRESET_BALANCE
  task_array.[N].av_parameters.[N].video.ref_frames_count
    integer    Maximum number of reference frames. \n\nValue range: \n- H.264: [1, 8]. The default value is **4**. \n-\tH.265: The value is fixed at **4**. \n\n \n
  task_array.[N].av_parameters.[N].video.max_iframes_interval
    integer    Maximum I-frame interval.
    
     The value ranges from 2 to 10.
    
     Default value: **5**
    
     Unit: second
  task_array.[N].av_parameters.[N].video.bframes_count
    integer    Maximum number of B-frames.
    
     Value range:
     - H.264: 0 to 7. The default value is **4**.
     - H.265: 0 to 7. The default value is **7**.
    
     Unit: frame
  task_array.[N].av_parameters.[N].video.frame_rate
    integer    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  task_array.[N].av_parameters.[N].video.frame_rate_float
    number    Float frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  task_array.[N].av_parameters.[N].video.sync_timestamp
    boolean    Whether to adjust the timestamp when the frame rate is reduced.
    
     Possible values:
    
     - false: Do not adjust the timestamp.
     -true: Re-calculate the timestamp based on the configured frame rate.
  task_array.[N].av_parameters.[N].video.width
    integer    Video width (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 4,096 for H.264.
     -  A multiple of 4 from 320 to 4,096 for H.265.
  task_array.[N].av_parameters.[N].video.height
    integer    Video height (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 2,880 for H.264.
     -  A multiple of 4 from 240 to 2,880 for H.265.
  task_array.[N].av_parameters.[N].video.aspect_ratio
    integer    Aspect ratio.
    
    
     Possible values are:
     - **0**: aspect ratio of the input video
     - **1**: 16:9 (with black bars)
     - **2**: 18:9 (without black bars)
  task_array.[N].av_parameters.[N].video.black_cut
    integer    Whether to enable black bar removal.
    
     Possible values are:
     - 0: Disable black bar removal.
     - 1: Enable black bar removal and low-complexity algorithms for long videos (>5 minutes).
     - 2: Enable black bar removal and high-complexity algorithms for short videos (≤5 minutes).
  task_array.[N].av_parameters.[N].video.GOP_structure
    boolean    GOP type.
    
     Possible values are:
     - 0: closed GOP
     - 1: open GOP
  task_array.[N].av_parameters.[N].video.sr_factor
    string    SR scale factor. The value is **2**.
  task_array.[N].av_parameters.[N].video.stream_name
    string    stream name
  task_array.[N].av_parameters.[N].audio.output_policy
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
  task_array.[N].av_parameters.[N].audio.codec
    integer    Audio codec.
    
     Possible values are:
     - 1: AAC
     - 2: HEAAC1
     - 3: HEAAC2
     - 4: MP3
  task_array.[N].av_parameters.[N].audio.sample_rate
    integer    Audio sampling rate.
    
     Possible values are:
     - 1: AUDIO_SAMPLE_AUTO
     - 2: AUDIO_SAMPLE_22050 (22,050 Hz)
     - 3: AUDIO_SAMPLE_32000 (32,000 Hz)
     - 4: AUDIO_SAMPLE_44100 (44,100 Hz)
     - 5: AUDIO_SAMPLE_48000 (48,000 Hz)
     - 6: AUDIO_SAMPLE_96000 (96,000 Hz)
  task_array.[N].av_parameters.[N].audio.bitrate
    integer    Audio bitrate.
    
     The value is 0 or ranges from 8 to 1,000.
    
     Unit: kbit/s
  task_array.[N].av_parameters.[N].audio.channels
    integer    Number of audio channels.
    
     Possible values are:
     - 1: AUDIO_CHANNELS_1
     - 2: AUDIO_CHANNELS_2
     - 6: AUDIO_CHANNELS_5_1
  task_array.[N].av_parameters.[N].common.QDS
    boolean    Whether to enable QDS.
     0: disabled (default option)
     1: enabled
  task_array.[N].av_parameters.[N].common.PVC
    boolean    Whether to enable low bitrate HD.
     Possible values are:
     - false: disabled.
     - true: enabled.
    
     Default value: false
  task_array.[N].av_parameters.[N].common.PVC_version
    string    PVC version. This parameter is used only when PVC is enabled.
     2.0_normal: Perceptual coding 2.0 (bitrate reduced by 30% to 40%)
     2.0_high: Perceptual coding 2.0 and image enhancement
  task_array.[N].av_parameters.[N].common.PVC_strength
    string    Perceptual strength. This parameter is used only when PVC is enabled. The default value is 100.
     100: The subjective quality remains unchanged.
     70: The subjective quality decreases.
  task_array.[N].av_parameters.[N].common.hls_interval
    integer    HLS segment duration. This parameter is used only when pack_type is set to 1 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  task_array.[N].av_parameters.[N].common.dash_interval
    integer    Dash segment duration. This parameter is used only when pack_type is set to 2 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  task_array.[N].av_parameters.[N].common.pack_type
    integer    Packaging type.
    
     Possible values are:
     - 1: HLS
     - 2: DASH
     - 3: HLS+DASH
     - 4: MP4
     - 5: MP3
     - 6: ADTS
     > If pack_type is set to 5 or 6, do not set video parameters.
  task_array.[N].av_parameters.[N].output.bucket
    string    OBS bucket name
  task_array.[N].av_parameters.[N].output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].av_parameters.[N].output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].av_parameters.[N].output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].av_parameters.[N].output_filename
    string    Name of an output file.
  task_array.[N].additional_manifests.[N].manifest_name_modifier
    string    Customized index suffix
  task_array.[N].additional_manifests.[N].selected_outputs.[N]
    array<string>    Selected stream Name
  task_array.[N].metadata.[N].name
    string    name of metadata
  task_array.[N].metadata.[N].value
    string    value of metadata
  is_truncated
    integer    Whether the query results are truncated. Possible values are:
     - **1**: Query results are truncated. Some results are not returned. You can set the page and size parameters to continue the query.
     - **0**: Query results are not truncated. All results are returned.
  total
    integer    Number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_truncated": 0,
  "task_array": [
    {
      "create_time": 20200310031605,
      "end_time": 20200310031623,
      "input": {
        "bucket": "zitest",
        "location": "cn-north-7",
        "object": "ziqiantest.mp4"
      },
      "output": {
        "bucket": "zitest",
        "location": "cn-north-7",
        "object": "test"
      },
      "output_file_name": [
        "ziqiantest_1_480X270_199_0.m3u8"
      ],
      "status": "SUCCEEDED",
      "task_id": 22123973,
      "trans_template_id": [
        4
      ],
      "transcode_detail": {
        "input_file": {
          "audio_info": [
            {
              "bitrate": 128,
              "bitrate_bps": 0,
              "channels": 2,
              "codec": "AAC",
              "sample": 48000
            }
          ],
          "duration": 59,
          "duration_ms": 0,
          "format": "MOV",
          "size": 2494653,
          "video_info": {
            "bitrate": 199,
            "bitrate_bps": 0,
            "codec": "HEVC",
            "frame_rate": 25000,
            "height": 270,
            "width": 480
          }
        },
        "multitask_info": [
          {
            "output_file": {
              "audio_info": [
                {
                  "bitrate": 64,
                  "bitrate_bps": 0,
                  "channels": 2,
                  "codec": "HEAAC",
                  "sample": 44100
                }
              ],
              "duration": 59,
              "duration_ms": 0,
              "format": "HLS",
              "size": 2180,
              "video_info": {
                "bitrate": 231,
                "bitrate_bps": 0,
                "codec": "H264",
                "frame_rate": 25000,
                "height": 270,
                "width": 480
              }
            },
            "template_id": 4
          }
        ]
      }
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
