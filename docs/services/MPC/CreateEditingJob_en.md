# CreateEditingJob

Create a clipping task to crop multiple video files into multiple video segments and combine these video segments into one video. The clipping and stitching functions can be used independently.

The video file to be edited must be stored in an OBS bucket in the same region as the media processing service, and the OBS bucket must be authorized.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/editing/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --clips.[N].input.bucket
    optional    string    body    OBS bucket name
  --clips.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --clips.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --clips.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --clips.[N].timeline_end
    optional    string    body    -
  --clips.[N].timeline_start
    optional    string    body    -
  --concat.inputs.[N].bucket
    optional    string    body    OBS bucket name
  --concat.inputs.[N].file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --concat.inputs.[N].location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --concat.inputs.[N].object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --concats.[N].av_parameters.[N].audio.bitrate
    optional    integer    body    Audio bitrate.
    
     The value is 0 or ranges from 8 to 1,000.
    
     Unit: kbit/s
  --concats.[N].av_parameters.[N].audio.channels
    optional    integer    body    Number of audio channels.
    
     Possible values are:
     - 1: AUDIO_CHANNELS_1
     - 2: AUDIO_CHANNELS_2
     - 6: AUDIO_CHANNELS_5_1
  --concats.[N].av_parameters.[N].audio.codec
    optional    integer    body    Audio codec.
    
     Possible values are:
     - 1: AAC
     - 2: HEAAC1
     - 3: HEAAC2
     - 4: MP3
  --concats.[N].av_parameters.[N].audio.output_policy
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
  --concats.[N].av_parameters.[N].audio.sample_rate
    optional    integer    body    Audio sampling rate.
    
     Possible values are:
     - 1: AUDIO_SAMPLE_AUTO
     - 2: AUDIO_SAMPLE_22050 (22,050 Hz)
     - 3: AUDIO_SAMPLE_32000 (32,000 Hz)
     - 4: AUDIO_SAMPLE_44100 (44,100 Hz)
     - 5: AUDIO_SAMPLE_48000 (48,000 Hz)
     - 6: AUDIO_SAMPLE_96000 (96,000 Hz)
  --concats.[N].av_parameters.[N].common.PVC
    optional    boolean    body    Whether to enable low bitrate HD.
     Possible values are:
     - false: disabled.
     - true: enabled.
    
     Default value: false
  --concats.[N].av_parameters.[N].common.PVC_strength
    optional    string    body    Perceptual strength. This parameter is used only when PVC is enabled. The default value is 100.
     100: The subjective quality remains unchanged.
     70: The subjective quality decreases.
  --concats.[N].av_parameters.[N].common.PVC_version
    optional    string    body    PVC version. This parameter is used only when PVC is enabled.
     2.0_normal: Perceptual coding 2.0 (bitrate reduced by 30% to 40%)
     2.0_high: Perceptual coding 2.0 and image enhancement
  --concats.[N].av_parameters.[N].common.QDS
    optional    boolean    body    Whether to enable QDS.
     0: disabled (default option)
     1: enabled
  --concats.[N].av_parameters.[N].common.dash_interval
    optional    integer    body    Dash segment duration. This parameter is used only when pack_type is set to 2 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --concats.[N].av_parameters.[N].common.hls_interval
    optional    integer    body    HLS segment duration. This parameter is used only when pack_type is set to 1 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --concats.[N].av_parameters.[N].common.pack_type
    optional    integer    body    Packaging type.
    
     Possible values are:
     - 1: HLS
     - 2: DASH
     - 3: HLS+DASH
     - 4: MP4
     - 5: MP3
     - 6: ADTS
     > If pack_type is set to 5 or 6, do not set video parameters.
  --concats.[N].av_parameters.[N].output.bucket
    optional    string    body    OBS bucket name
  --concats.[N].av_parameters.[N].output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --concats.[N].av_parameters.[N].output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --concats.[N].av_parameters.[N].output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --concats.[N].av_parameters.[N].output_filename
    optional    string    body    Name of an output file.
  --concats.[N].av_parameters.[N].video.GOP_structure
    optional    boolean    body    GOP type.
    
     Possible values are:
     - 0: closed GOP
     - 1: open GOP
  --concats.[N].av_parameters.[N].video.aspect_ratio
    optional    integer    body    Aspect ratio.
    
    
     Possible values are:
     - **0**: aspect ratio of the input video
     - **1**: 16:9 (with black bars)
     - **2**: 18:9 (without black bars)
  --concats.[N].av_parameters.[N].video.bframes_count
    optional    integer    body    Maximum number of B-frames.
    
     Value range:
     - H.264: 0 to 7. The default value is **4**.
     - H.265: 0 to 7. The default value is **7**.
    
     Unit: frame
  --concats.[N].av_parameters.[N].video.bitrate
    optional    integer    body    Average output bitrate.
    
     Its value is **0** or an integer ranging from 40 to 50,000.
    
     Unit: kbit/s
    
     If this parameter is set to **0**, the average output bitrate is an adaptive value.
  --concats.[N].av_parameters.[N].video.black_cut
    optional    integer    body    Whether to enable black bar removal.
    
     Possible values are:
     - 0: Disable black bar removal.
     - 1: Enable black bar removal and low-complexity algorithms for long videos (>5 minutes).
     - 2: Enable black bar removal and high-complexity algorithms for short videos (≤5 minutes).
  --concats.[N].av_parameters.[N].video.buf_size
    optional    integer    body    It is suggested to set the buffer size to match max_bitrate when using CCRF to avoid encoder buffer overflow
    
    Its value is **0** or an integer ranging from 40 to 80,000.
    
    Unit：kbit
  --concats.[N].av_parameters.[N].video.codec
    optional    integer    body    Video codec.
    
     Possible values are:
     - **1**: VIDEO_CODEC_H264
     - **2**: VIDEO_CODEC_H265
  --concats.[N].av_parameters.[N].video.crf
    optional    object    body    Control factor of the constant video bit rate.
    
    Value range: [0, 51]
  --concats.[N].av_parameters.[N].video.frame_rate
    optional    integer    body    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --concats.[N].av_parameters.[N].video.frame_rate_float
    optional    number    body    Float frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --concats.[N].av_parameters.[N].video.height
    optional    integer    body    Video height (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 2,880 for H.264.
     -  A multiple of 4 from 240 to 2,880 for H.265.
  --concats.[N].av_parameters.[N].video.level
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
     - 16: VIDEO_LEVEL_x_x
  --concats.[N].av_parameters.[N].video.max_bitrate
    optional    integer    body    Maximum output bit rate, based on CRF, and set the max_bitrate field to enable CCRF.
    
    Its value is **0** or an integer ranging from 40 to 800,000.
    
    
    Unit: kbit/s
    
    This parameter is used when the CRF is used. 
    Set this parameter based on the average bit rate of the original video (generally 1.5 times).
  --concats.[N].av_parameters.[N].video.max_iframes_interval
    optional    integer    body    Maximum I-frame interval.
    
     The value ranges from 2 to 10.
    
     Default value: **5**
    
     Unit: second
  --concats.[N].av_parameters.[N].video.output_policy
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
  --concats.[N].av_parameters.[N].video.preset
    optional    integer    body    Encoding quality.
    
     Possible values are:
    - 1: VIDEO_PRESET_SPEED
    - 3: VIDEO_PRESET_HIGHQUALITY
    - 4: VIDEO_PRESET_QUALITY
    - 5: VIDEO_PRESET_BALANCE
  --concats.[N].av_parameters.[N].video.profile
    optional    integer    body    Encoding profile.
    
     Possible values are:
     - 1: VIDEO_PROFILE_H264_BASE
     - 2: VIDEO_PROFILE_H264_MAIN
     - 3: VIDEO_PROFILE_H264_HIGH
     - 4: VIDEO_PROFILE_H265_MAIN
  --concats.[N].av_parameters.[N].video.ref_frames_count
    optional    integer    body    Maximum number of reference frames. \n\nValue range: \n- H.264: [1, 8]. The default value is **4**. \n-\tH.265: The value is fixed at **4**. \n\n \n
  --concats.[N].av_parameters.[N].video.sr_factor
    optional    string    body    SR scale factor. The value is **2**.
  --concats.[N].av_parameters.[N].video.stream_name
    optional    string    body    stream name
  --concats.[N].av_parameters.[N].video.sync_timestamp
    optional    boolean    body    Whether to adjust the timestamp when the frame rate is reduced.
    
     Possible values:
    
     - false: Do not adjust the timestamp.
     -true: Re-calculate the timestamp based on the configured frame rate.
  --concats.[N].av_parameters.[N].video.width
    optional    integer    body    Video width (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 4,096 for H.264.
     -  A multiple of 4 from 320 to 4,096 for H.265.
  --concats.[N].image_watermark_settings.[N]
    optional    array<string>    body    -
  --concats.[N].inputs.[N].bucket
    optional    string    body    OBS bucket name
  --concats.[N].inputs.[N].file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --concats.[N].inputs.[N].location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --concats.[N].inputs.[N].object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --concats.[N].output.bucket
    optional    string    body    OBS bucket name
  --concats.[N].output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --concats.[N].output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --concats.[N].output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --concats.[N].trans_template_ids.[N]
    optional    array<integer>    body    -
  --edit_settings.[N].av_parameter.audio.bitrate
    optional    integer    body    Audio bitrate.
    
     The value is 0 or ranges from 8 to 1,000.
    
     Unit: kbit/s
  --edit_settings.[N].av_parameter.audio.channels
    optional    integer    body    Number of audio channels.
    
     Possible values are:
     - 1: AUDIO_CHANNELS_1
     - 2: AUDIO_CHANNELS_2
     - 6: AUDIO_CHANNELS_5_1
  --edit_settings.[N].av_parameter.audio.codec
    optional    integer    body    Audio codec.
    
     Possible values are:
     - 1: AAC
     - 2: HEAAC1
     - 3: HEAAC2
     - 4: MP3
  --edit_settings.[N].av_parameter.audio.output_policy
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
  --edit_settings.[N].av_parameter.audio.sample_rate
    optional    integer    body    Audio sampling rate.
    
     Possible values are:
     - 1: AUDIO_SAMPLE_AUTO
     - 2: AUDIO_SAMPLE_22050 (22,050 Hz)
     - 3: AUDIO_SAMPLE_32000 (32,000 Hz)
     - 4: AUDIO_SAMPLE_44100 (44,100 Hz)
     - 5: AUDIO_SAMPLE_48000 (48,000 Hz)
     - 6: AUDIO_SAMPLE_96000 (96,000 Hz)
  --edit_settings.[N].av_parameter.common.PVC
    optional    boolean    body    Whether to enable low bitrate HD.
     Possible values are:
     - false: disabled.
     - true: enabled.
    
     Default value: false
  --edit_settings.[N].av_parameter.common.PVC_strength
    optional    string    body    Perceptual strength. This parameter is used only when PVC is enabled. The default value is 100.
     100: The subjective quality remains unchanged.
     70: The subjective quality decreases.
  --edit_settings.[N].av_parameter.common.PVC_version
    optional    string    body    PVC version. This parameter is used only when PVC is enabled.
     2.0_normal: Perceptual coding 2.0 (bitrate reduced by 30% to 40%)
     2.0_high: Perceptual coding 2.0 and image enhancement
  --edit_settings.[N].av_parameter.common.QDS
    optional    boolean    body    Whether to enable QDS.
     0: disabled (default option)
     1: enabled
  --edit_settings.[N].av_parameter.common.dash_interval
    optional    integer    body    Dash segment duration. This parameter is used only when pack_type is set to 2 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --edit_settings.[N].av_parameter.common.hls_interval
    optional    integer    body    HLS segment duration. This parameter is used only when pack_type is set to 1 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --edit_settings.[N].av_parameter.common.pack_type
    optional    integer    body    Packaging type.
    
     Possible values are:
     - 1: HLS
     - 2: DASH
     - 3: HLS+DASH
     - 4: MP4
     - 5: MP3
     - 6: ADTS
     > If pack_type is set to 5 or 6, do not set video parameters.
  --edit_settings.[N].av_parameter.output.bucket
    optional    string    body    OBS bucket name
  --edit_settings.[N].av_parameter.output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --edit_settings.[N].av_parameter.output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --edit_settings.[N].av_parameter.output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --edit_settings.[N].av_parameter.output_filename
    optional    string    body    Name of an output file.
  --edit_settings.[N].av_parameter.video.GOP_structure
    optional    boolean    body    GOP type.
    
     Possible values are:
     - 0: closed GOP
     - 1: open GOP
  --edit_settings.[N].av_parameter.video.aspect_ratio
    optional    integer    body    Aspect ratio.
    
    
     Possible values are:
     - **0**: aspect ratio of the input video
     - **1**: 16:9 (with black bars)
     - **2**: 18:9 (without black bars)
  --edit_settings.[N].av_parameter.video.bframes_count
    optional    integer    body    Maximum number of B-frames.
    
     Value range:
     - H.264: 0 to 7. The default value is **4**.
     - H.265: 0 to 7. The default value is **7**.
    
     Unit: frame
  --edit_settings.[N].av_parameter.video.bitrate
    optional    integer    body    Average output bitrate.
    
     Its value is **0** or an integer ranging from 40 to 50,000.
    
     Unit: kbit/s
    
     If this parameter is set to **0**, the average output bitrate is an adaptive value.
  --edit_settings.[N].av_parameter.video.black_cut
    optional    integer    body    Whether to enable black bar removal.
    
     Possible values are:
     - 0: Disable black bar removal.
     - 1: Enable black bar removal and low-complexity algorithms for long videos (>5 minutes).
     - 2: Enable black bar removal and high-complexity algorithms for short videos (≤5 minutes).
  --edit_settings.[N].av_parameter.video.buf_size
    optional    integer    body    It is suggested to set the buffer size to match max_bitrate when using CCRF to avoid encoder buffer overflow
    
    Its value is **0** or an integer ranging from 40 to 80,000.
    
    Unit：kbit
  --edit_settings.[N].av_parameter.video.codec
    optional    integer    body    Video codec.
    
     Possible values are:
     - **1**: VIDEO_CODEC_H264
     - **2**: VIDEO_CODEC_H265
  --edit_settings.[N].av_parameter.video.crf
    optional    object    body    Control factor of the constant video bit rate.
    
    Value range: [0, 51]
  --edit_settings.[N].av_parameter.video.frame_rate
    optional    integer    body    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --edit_settings.[N].av_parameter.video.frame_rate_float
    optional    number    body    Float frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --edit_settings.[N].av_parameter.video.height
    optional    integer    body    Video height (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 2,880 for H.264.
     -  A multiple of 4 from 240 to 2,880 for H.265.
  --edit_settings.[N].av_parameter.video.level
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
     - 16: VIDEO_LEVEL_x_x
  --edit_settings.[N].av_parameter.video.max_bitrate
    optional    integer    body    Maximum output bit rate, based on CRF, and set the max_bitrate field to enable CCRF.
    
    Its value is **0** or an integer ranging from 40 to 800,000.
    
    
    Unit: kbit/s
    
    This parameter is used when the CRF is used. 
    Set this parameter based on the average bit rate of the original video (generally 1.5 times).
  --edit_settings.[N].av_parameter.video.max_iframes_interval
    optional    integer    body    Maximum I-frame interval.
    
     The value ranges from 2 to 10.
    
     Default value: **5**
    
     Unit: second
  --edit_settings.[N].av_parameter.video.output_policy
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
  --edit_settings.[N].av_parameter.video.preset
    optional    integer    body    Encoding quality.
    
     Possible values are:
    - 1: VIDEO_PRESET_SPEED
    - 3: VIDEO_PRESET_HIGHQUALITY
    - 4: VIDEO_PRESET_QUALITY
    - 5: VIDEO_PRESET_BALANCE
  --edit_settings.[N].av_parameter.video.profile
    optional    integer    body    Encoding profile.
    
     Possible values are:
     - 1: VIDEO_PROFILE_H264_BASE
     - 2: VIDEO_PROFILE_H264_MAIN
     - 3: VIDEO_PROFILE_H264_HIGH
     - 4: VIDEO_PROFILE_H265_MAIN
  --edit_settings.[N].av_parameter.video.ref_frames_count
    optional    integer    body    Maximum number of reference frames. \n\nValue range: \n- H.264: [1, 8]. The default value is **4**. \n-\tH.265: The value is fixed at **4**. \n\n \n
  --edit_settings.[N].av_parameter.video.sr_factor
    optional    string    body    SR scale factor. The value is **2**.
  --edit_settings.[N].av_parameter.video.stream_name
    optional    string    body    stream name
  --edit_settings.[N].av_parameter.video.sync_timestamp
    optional    boolean    body    Whether to adjust the timestamp when the frame rate is reduced.
    
     Possible values:
    
     - false: Do not adjust the timestamp.
     -true: Re-calculate the timestamp based on the configured frame rate.
  --edit_settings.[N].av_parameter.video.width
    optional    integer    body    Video width (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 4,096 for H.264.
     -  A multiple of 4 from 320 to 4,096 for H.265.
  --edit_settings.[N].heads.[N].bucket
    optional    string    body    OBS bucket name
  --edit_settings.[N].heads.[N].file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --edit_settings.[N].heads.[N].location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --edit_settings.[N].heads.[N].object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --edit_settings.[N].image_watermarks.[N]
    optional    array<string>    body    -
  --edit_settings.[N].mosaics.[N].dx
    optional    string    body    -
  --edit_settings.[N].mosaics.[N].dy
    optional    string    body    -
  --edit_settings.[N].mosaics.[N].height
    optional    string    body    -
  --edit_settings.[N].mosaics.[N].timeline_duration
    optional    string    body    -
  --edit_settings.[N].mosaics.[N].timeline_start
    optional    string    body    -
  --edit_settings.[N].mosaics.[N].width
    optional    string    body    -
  --edit_settings.[N].output.bucket
    optional    string    body    OBS bucket name
  --edit_settings.[N].output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --edit_settings.[N].output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --edit_settings.[N].output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --edit_settings.[N].tails.[N].bucket
    optional    string    body    OBS bucket name
  --edit_settings.[N].tails.[N].file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --edit_settings.[N].tails.[N].location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --edit_settings.[N].tails.[N].object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --edit_settings.[N].timeline_end
    optional    string    body    -
  --edit_settings.[N].timeline_start
    optional    string    body    -
  --edit_settings.[N].trans_template_id
    optional    integer    body    -
  --edit_type.[N]
    optional    array<string>    body    -
  --image_watermark_settings.[N]
    optional    array<string>    body    -
  --input.bucket
    optional    string    body    OBS bucket name
  --input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --mix.inputs.[N].audio_policy
    optional    string    body    -
  --mix.inputs.[N].input.bucket
    optional    string    body    OBS bucket name
  --mix.inputs.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --mix.inputs.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --mix.inputs.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --mix.inputs.[N].pane_id
    optional    string    body    -
  --mix.layout.panes.[N].height
    optional    string    body    -
  --mix.layout.panes.[N].pane_id
    optional    string    body    -
  --mix.layout.panes.[N].width
    optional    string    body    -
  --mix.layout.panes.[N].x
    optional    string    body    -
  --mix.layout.panes.[N].y
    optional    string    body    -
  --output_setting.audio.bitrate
    optional    integer    body    -
  --output_setting.audio.channels
    optional    string    body    -
  --output_setting.audio.codec
    optional    string    body    -
  --output_setting.audio.sample
    optional    integer    body    -
  --output_setting.format
    optional    string    body    -
  --output_setting.hls.interval
    optional    integer    body    -
  --output_setting.output.bucket
    optional    string    body    OBS bucket name
  --output_setting.output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --output_setting.output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --output_setting.output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --output_setting.video.bitrate
    optional    integer    body    -
  --output_setting.video.codec
    optional    string    body    -
  --output_setting.video.frame_rate
    optional    integer    body    -
  --output_setting.video.height
    optional    integer    body    -
  --output_setting.video.reference
    optional    string    body    -
  --output_setting.video.width
    optional    integer    body    -
  --user_data
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateEditingJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateEditingJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clips": [
      {
        "input": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "timeline_end": "string",
        "timeline_start": "string"
      }
    ],
    "concat": {
      "inputs": [
        {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        }
      ]
    },
    "concats": [
      {
        "av_parameters": [
          {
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
            "output": {
              "bucket": "string",
              "file_name": "string",
              "location": "string",
              "object": "string"
            },
            "output_filename": "string",
            "video": {
              "GOP_structure": true,
              "aspect_ratio": 0,
              "bframes_count": 0,
              "bitrate": 0,
              "black_cut": 0,
              "buf_size": 0,
              "codec": 0,
              "crf": {},
              "frame_rate": 0,
              "frame_rate_float": 0,
              "height": 0,
              "level": 0,
              "max_bitrate": 0,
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
          }
        ],
        "image_watermark_settings": [
          {}
        ],
        "inputs": [
          {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          }
        ],
        "output": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "trans_template_ids": [
          {}
        ]
      }
    ],
    "edit_settings": [
      {
        "av_parameter": {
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
          "output": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "output_filename": "string",
          "video": {
            "GOP_structure": true,
            "aspect_ratio": 0,
            "bframes_count": 0,
            "bitrate": 0,
            "black_cut": 0,
            "buf_size": 0,
            "codec": 0,
            "crf": {},
            "frame_rate": 0,
            "frame_rate_float": 0,
            "height": 0,
            "level": 0,
            "max_bitrate": 0,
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
        "heads": [
          {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          }
        ],
        "image_watermarks": [
          {}
        ],
        "mosaics": [
          {
            "dx": "string",
            "dy": "string",
            "height": "string",
            "timeline_duration": "string",
            "timeline_start": "string",
            "width": "string"
          }
        ],
        "output": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "tails": [
          {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          }
        ],
        "timeline_end": "string",
        "timeline_start": "string",
        "trans_template_id": 0
      }
    ],
    "edit_type": [
      {}
    ],
    "image_watermark_settings": [
      {}
    ],
    "input": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "mix": {
      "inputs": [
        {
          "audio_policy": "DISCARD",
          "input": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "pane_id": "string"
        }
      ],
      "layout": {
        "panes": [
          {
            "height": "string",
            "pane_id": "string",
            "width": "string",
            "x": "string",
            "y": "string"
          }
        ]
      }
    },
    "output_setting": {
      "audio": {
        "bitrate": 0,
        "channels": "string",
        "codec": "string",
        "sample": 0
      },
      "format": "MP4",
      "hls": {
        "interval": 0
      },
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "video": {
        "bitrate": 0,
        "codec": "H264",
        "frame_rate": 0,
        "height": 0,
        "reference": "MAX",
        "width": 0
      }
    },
    "user_data": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateEditingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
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
