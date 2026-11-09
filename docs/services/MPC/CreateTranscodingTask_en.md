# CreateTranscodingTask

This API is used to create a transcoding task to transcode media files, and add watermarks and capture snapshots during transcoding. A transcoding template must be configured before video transcoding.
 Ensure that an input media file is stored in an OBS bucket in the same region as MPC and the permission for accessing the OBS bucket has been granted to MPC.


- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/transcodings`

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
  --output.bucket
    required    string    body    OBS bucket name
  --output.location
    required    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --output.object
    required    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --additional_manifests.[N].manifest_name_modifier
    optional    string    body    Customized index suffix
  --additional_manifests.[N].selected_outputs.[N]
    optional    array<string>    body    Selected stream Name
  --audio_process.auto_volume_setting.low_limit
    optional    string    body    -
  --audio_process.auto_volume_setting.target_value
    optional    string    body    -
  --audio_process.origin_reserve_policy
    optional    string    body    -
  --audio_process.volume
    optional    string    body    Volume adjustment method. In this case, the volume adjustment amplitude needs to set.
    
     Possible values are:
     - auto: Adjust the volume automatically.
     - dynamic: Adjust the volume manually.
  --audio_process.volume_expr
    optional    integer    body    Volume adjustment amplitude. This parameter is used only when volume is set to dynamic.
    
     The value ranges from -15 to 15.
    
     Unit: dB
  --audio_track.left
    optional    integer    body    ID of the audio track where the left audio channel is
  --audio_track.right
    optional    integer    body    ID of the audio track where the right audio channel is
  --audio_track.type
    optional    integer    body    Audio track selection method.
    
     Possible values are:
     - 0: default selection
     - 1: manual selection
  --av_parameters.[N].audio.bitrate
    optional    integer    body    Audio bitrate.
    
     The value is 0 or ranges from 8 to 1,000.
    
     Unit: kbit/s
  --av_parameters.[N].audio.channels
    optional    integer    body    Number of audio channels.
    
     Possible values are:
     - 1: AUDIO_CHANNELS_1
     - 2: AUDIO_CHANNELS_2
     - 6: AUDIO_CHANNELS_5_1
  --av_parameters.[N].audio.codec
    optional    integer    body    Audio codec.
    
     Possible values are:
     - 1: AAC
     - 2: HEAAC1
     - 3: HEAAC2
     - 4: MP3
  --av_parameters.[N].audio.output_policy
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
  --av_parameters.[N].audio.sample_rate
    optional    integer    body    Audio sampling rate.
    
     Possible values are:
     - 1: AUDIO_SAMPLE_AUTO
     - 2: AUDIO_SAMPLE_22050 (22,050 Hz)
     - 3: AUDIO_SAMPLE_32000 (32,000 Hz)
     - 4: AUDIO_SAMPLE_44100 (44,100 Hz)
     - 5: AUDIO_SAMPLE_48000 (48,000 Hz)
     - 6: AUDIO_SAMPLE_96000 (96,000 Hz)
  --av_parameters.[N].common.PVC
    optional    boolean    body    Whether to enable low bitrate HD.
     Possible values are:
     - false: disabled.
     - true: enabled.
    
     Default value: false
  --av_parameters.[N].common.PVC_strength
    optional    string    body    Perceptual strength. This parameter is used only when PVC is enabled. The default value is 100.
     100: The subjective quality remains unchanged.
     70: The subjective quality decreases.
  --av_parameters.[N].common.PVC_version
    optional    string    body    PVC version. This parameter is used only when PVC is enabled.
     2.0_normal: Perceptual coding 2.0 (bitrate reduced by 30% to 40%)
     2.0_high: Perceptual coding 2.0 and image enhancement
  --av_parameters.[N].common.QDS
    optional    boolean    body    Whether to enable QDS.
     0: disabled (default option)
     1: enabled
  --av_parameters.[N].common.dash_interval
    optional    integer    body    Dash segment duration. This parameter is used only when pack_type is set to 2 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --av_parameters.[N].common.hls_interval
    optional    integer    body    HLS segment duration. This parameter is used only when pack_type is set to 1 or 3.
    
     The value ranges from 2 to 10.
    
     Default value: 5
    
     Unit: s
  --av_parameters.[N].common.pack_type
    optional    integer    body    Packaging type.
    
     Possible values are:
     - 1: HLS
     - 2: DASH
     - 3: HLS+DASH
     - 4: MP4
     - 5: MP3
     - 6: ADTS
     > If pack_type is set to 5 or 6, do not set video parameters.
  --av_parameters.[N].output.bucket
    optional    string    body    OBS bucket name
  --av_parameters.[N].output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --av_parameters.[N].output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --av_parameters.[N].output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --av_parameters.[N].output_filename
    optional    string    body    Name of an output file.
  --av_parameters.[N].video.GOP_structure
    optional    boolean    body    GOP type.
    
     Possible values are:
     - 0: closed GOP
     - 1: open GOP
  --av_parameters.[N].video.aspect_ratio
    optional    integer    body    Aspect ratio.
    
    
     Possible values are:
     - **0**: aspect ratio of the input video
     - **1**: 16:9 (with black bars)
     - **2**: 18:9 (without black bars)
  --av_parameters.[N].video.bframes_count
    optional    integer    body    Maximum number of B-frames.
    
     Value range:
     - H.264: 0 to 7. The default value is **4**.
     - H.265: 0 to 7. The default value is **7**.
    
     Unit: frame
  --av_parameters.[N].video.bitrate
    optional    integer    body    Average output bitrate.
    
     Its value is **0** or an integer ranging from 40 to 50,000.
    
     Unit: kbit/s
    
     If this parameter is set to **0**, the average output bitrate is an adaptive value.
  --av_parameters.[N].video.black_cut
    optional    integer    body    Whether to enable black bar removal.
    
     Possible values are:
     - 0: Disable black bar removal.
     - 1: Enable black bar removal and low-complexity algorithms for long videos (>5 minutes).
     - 2: Enable black bar removal and high-complexity algorithms for short videos (≤5 minutes).
  --av_parameters.[N].video.buf_size
    optional    integer    body    It is suggested to set the buffer size to match max_bitrate when using CCRF to avoid encoder buffer overflow
    
    Its value is **0** or an integer ranging from 40 to 80,000.
    
    Unit：kbit
  --av_parameters.[N].video.codec
    optional    integer    body    Video codec.
    
     Possible values are:
     - **1**: VIDEO_CODEC_H264
     - **2**: VIDEO_CODEC_H265
  --av_parameters.[N].video.crf
    optional    object    body    Control factor of the constant video bit rate.
    
    Value range: [0, 51]
  --av_parameters.[N].video.frame_rate
    optional    integer    body    Frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --av_parameters.[N].video.frame_rate_float
    optional    number    body    Float frame rate.
    
     The value is 0 or ranges from 5 to 60. The value 0 indicates adaptive frame rate.
    
     Unit: FPS
    
     > If the configured frame rate is not within the value range, the value is automatically changed to 0. If the configured frame rate is higher than the frame rate of the input file, the value is automatically changed to the frame rate of the input file.
  --av_parameters.[N].video.height
    optional    integer    body    Video height (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 2,880 for H.264.
     -  A multiple of 4 from 240 to 2,880 for H.265.
  --av_parameters.[N].video.level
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
  --av_parameters.[N].video.max_bitrate
    optional    integer    body    Maximum output bit rate, based on CRF, and set the max_bitrate field to enable CCRF.
    
    Its value is **0** or an integer ranging from 40 to 800,000.
    
    
    Unit: kbit/s
    
    This parameter is used when the CRF is used. 
    Set this parameter based on the average bit rate of the original video (generally 1.5 times).
  --av_parameters.[N].video.max_iframes_interval
    optional    integer    body    Maximum I-frame interval.
    
     The value ranges from 2 to 10.
    
     Default value: **5**
    
     Unit: second
  --av_parameters.[N].video.output_policy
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
  --av_parameters.[N].video.preset
    optional    integer    body    Encoding quality.
    
     Possible values are:
    - 1: VIDEO_PRESET_SPEED
    - 3: VIDEO_PRESET_HIGHQUALITY
    - 4: VIDEO_PRESET_QUALITY
    - 5: VIDEO_PRESET_BALANCE
  --av_parameters.[N].video.profile
    optional    integer    body    Encoding profile.
    
     Possible values are:
     - 1: VIDEO_PROFILE_H264_BASE
     - 2: VIDEO_PROFILE_H264_MAIN
     - 3: VIDEO_PROFILE_H264_HIGH
     - 4: VIDEO_PROFILE_H265_MAIN
  --av_parameters.[N].video.ref_frames_count
    optional    integer    body    Maximum number of reference frames. \n\nValue range: \n- H.264: [1, 8]. The default value is **4**. \n-\tH.265: The value is fixed at **4**. \n\n \n
  --av_parameters.[N].video.sr_factor
    optional    string    body    SR scale factor. The value is **2**.
  --av_parameters.[N].video.stream_name
    optional    string    body    stream name
  --av_parameters.[N].video.sync_timestamp
    optional    boolean    body    Whether to adjust the timestamp when the frame rate is reduced.
    
     Possible values:
    
     - false: Do not adjust the timestamp.
     -true: Re-calculate the timestamp based on the configured frame rate.
  --av_parameters.[N].video.width
    optional    integer    body    Video width (unit: px).
    
     The value can be:
     -  A  multiple of 2 from 32 to 4,096 for H.264.
     -  A multiple of 4 from 320 to 4,096 for H.265.
  --crop.duration
    optional    integer    body    Duration of a captured video, starting from 0 seconds.
    
     Default value: 10
    
     Unit: s
  --digital_watermark.profile
    optional    string    body    example
  --domain_name
    optional    string    body    example
  --encryption.dash_encrypt.algorithm
    optional    string    body    -
  --encryption.dash_encrypt.drm_name
    optional    string    body    -
  --encryption.dash_encrypt.drm_system_id
    optional    string    body    -
  --encryption.dash_encrypt.encrypt_audio
    optional    boolean    body    -
  --encryption.dash_encrypt.iv
    optional    string    body    -
  --encryption.dash_encrypt.key
    optional    string    body    -
  --encryption.dash_encrypt.kid
    optional    string    body    -
  --encryption.dash_encrypt.manifest
    optional    string    body    -
  --encryption.dash_encrypt.pssh
    optional    string    body    -
  --encryption.hls_encrypt.algorithm
    optional    string    body    Encryption algorithm.
    
     Possible values are:
     - AES-128-CTR
     - AES-128-CBC
     - SM4CBC
    
     Default value: AES-128-CTR
  --encryption.hls_encrypt.iv
    optional    string    body    Initial vector, which is a random number in base64Binary format
  --encryption.hls_encrypt.key
    optional    string    body    Content encryption key, which is in base64Binary format
  --encryption.hls_encrypt.url
    optional    string    body    Address of Key Management Service (KMS) used by the tenant
  --encryption.multidrm.content_id
    optional    string    body    example
  --encryption.multidrm.drm_list.[N]
    optional    array<string>    body    example
  --encryption.multidrm.emi
    optional    integer    body    example
  --encryption.multidrm.encrypt_audio
    optional    integer    body    example
  --encryption.multidrm.streaming_mode
    optional    string    body    example
  --encryption.preview_duration
    optional    integer    body    example
  --image_sprites.[N].output.bucket
    optional    string    body    OBS bucket name
  --image_sprites.[N].output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --image_sprites.[N].output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --image_sprites.[N].output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --image_sprites.[N].output_object_name
    optional    string    body    The output filename for the sprite image after cropping. 
    
    If not specified, the default filename is:{inputName}_imageSprite_{sprite image id}_{number}.{format}.
    
    {sprite image id} and {number} Incrementing from 0
  --image_sprites.[N].params.column_count
    optional    integer    body    -Number of columns of small images in a Sprite sheet
    -The number of rows multiplied by the number of columns must not exceed 100.
  --image_sprites.[N].params.fill_type
    optional    string    body    Padding is the transcoding process used when the aspect ratio of the video stream differs from that of the original video. Available padding methods include:
    - stretch: which stretches each frame to fill the entire screen, may result in the transcode video being either compressed or stretched.
    - black: Keep the video aspect ratio unchanged, and fill the remaining edges with black.
    - white: Keep the video aspect ratio unchanged, and fill the remaining edges with white.
  --image_sprites.[N].params.format
    optional    string    body    Image format, with possible values of jpg and png. The default is jpg.
  --image_sprites.[N].params.height
    optional    integer    body    The maximum value of the height (short side) of the small image in a sprite sheet, and its range:0 and [96, 4096],unit:px。
    - When both width and height are 0, the resolutions are from the source.
    - When width is 0 and height is not 0, width is scaled proportionally.
    - When width is not 0 and height is 0, height is scaled proportionally.
    - When both width and height are not 0, the resolution will be as specified by the user.
  --image_sprites.[N].params.resolution_adaptive
    optional    string    body    Resolution, optional value:
    - open：Width represents the longer side of the video, and Height represents the shorter side.
    - close：Width represents the width of the video, and Height represents the height of the video.
  --image_sprites.[N].params.row_count
    optional    integer    body    -Number of rows of small images in a Sprite sheet
    -The number of rows multiplied by the number of columns must not exceed 100.
  --image_sprites.[N].params.sample_interval
    optional    integer    body    Sampling interval:
    -When sample_type is PERCENT, specify the percentage of the sampling interval, ranging (0,100].
    -When sample_type is TIME, it specifies the sampling interval in seconds, ranging (0,100].
  --image_sprites.[N].params.sample_type
    optional    string    body    Sampling type:
    - PERCENT: percentage
    - TIME: time interval
  --image_sprites.[N].params.width
    optional    integer    body    The maximum value of the width (long side) of the small image in a sprite sheet, and its range:0 and [96, 4096],unit:px。
    - When both width and height are 0, the resolutions are from the source.
    - When width is 0 and height is not 0, width is scaled proportionally.
    - When width is not 0 and height is 0, height is scaled proportionally.
    - When both width and height are not 0, the resolution will be as specified by the user.
  --image_sprites.[N].webvtt_object_name
    optional    string    body    After extracting the sprite sheet, the output path for the Web VTT file must be a relative path.
    If not specified, a relative path will be used by default:{inputName}_imageSprite_{sprite image id}.vtt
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
  --metadata.[N].name
    optional    string    body    name of metadata
  --metadata.[N].value
    optional    string    body    value of metadata
  --multi_audio.audio_files.[N].input.bucket
    optional    string    body    OBS bucket name
  --multi_audio.audio_files.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --multi_audio.audio_files.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --multi_audio.audio_files.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --multi_audio.audio_files.[N].tracks_info.[N].channel_layout
    optional    string    body    Audio channel layout of the audio track
  --multi_audio.audio_files.[N].tracks_info.[N].language
    optional    string    body    Language description of the audio track
  --multi_audio.default_language
    optional    string    body    Default track language.
  --multi_audio.tracks_info.[N].channel_layout
    optional    string    body    Audio channel layout of the audio track
  --multi_audio.tracks_info.[N].language
    optional    string    body    Language description of the audio track
  --output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --output_filenames.[N]
    optional    array<string>    body    Name of an output file.
    
     - If this parameter is specified, the output object name is object/file_name.
     - If this parameter is not specified, the output object name is object/xxx, where xxx is allocated by MPC.
  --pipeline_id
    optional    string    body    -
  --priority
    optional    integer    body    Task priority.
    
     Possible values are:
     - 9: high
     - 6: medium
  --project_id
    optional    string    body    example
  --quality_enhance.normal_enhance
    optional    string    body    example
  --quality_enhance.revive
    optional    string    body    example
  --quality_enhance.sdr_to_hdr
    optional    string    body    example
  --quality_enhance.video_enhance
    optional    string    body    Video enhancement mode. Possible values:
     - **REGENERATION**: old video repair.
     - **CONVERSION_SDR**: SDR output from UHD video.
     - **CONVERSION_HDR**: HDR output from UHD video.
     - **EFFICIENCY**: enhancement mode with efficiency first. In this mode, SDR is output, and the contrast and saturation are increased. When this value is used, other parameters at the same level can be left empty.
  --quality_enhance.video_settings.frc
    optional    string    body    Frame rate conversion status. Possible values:
     - ENABLED
     - DISABLED
  --special_effect.auto_detect
    optional    string    body    example
  --special_effect.effect_infos.[N].dx
    optional    string    body    example
  --special_effect.effect_infos.[N].dy
    optional    string    body    example
  --special_effect.effect_infos.[N].height
    optional    string    body    example
  --special_effect.effect_infos.[N].start_time
    optional    string    body    example
  --special_effect.effect_infos.[N].stop_time
    optional    string    body    example
  --special_effect.effect_infos.[N].width
    optional    string    body    example
  --special_effect.type
    optional    string    body    example
  --subtitle.input.bucket
    optional    string    body    OBS bucket name
  --subtitle.input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --subtitle.input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --subtitle.input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --subtitle.inputs.[N].input.bucket
    optional    string    body    OBS bucket name
  --subtitle.inputs.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --subtitle.inputs.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --subtitle.inputs.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --subtitle.inputs.[N].language
    optional    string    body    Language label
  --subtitle.subtitle_type
    optional    integer    body    Subtitle file type. Possible values:
    
     - **0**: No subtitle file is generated.
     - **1**: external subtitle file.
     - **2**: WebVTT file.
  --system_process.append_type
    optional    string    body    example
  --system_process.dash_index.bucket
    optional    string    body    OBS bucket name
  --system_process.dash_index.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --system_process.dash_index.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --system_process.dash_index.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --system_process.hls_index.bucket
    optional    string    body    OBS bucket name
  --system_process.hls_index.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --system_process.hls_index.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --system_process.hls_index.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --task_id
    optional    string    body    Task ID
  --template_extend.audio.channels.[N]
    optional    array<string>    body    Audio channel list. The value of this parameter will overwrite that of the parameter with the same name in the template group. If this parameter is not set, the value of the parameter in the template group is used.
  --template_extend.audio.codecs.[N]
    optional    array<string>    body    -
  --template_extend.audio.output_policy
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
  --template_extend.video.preset
    optional    string    body    Extended encoding quality. The value of this parameter will overwrite that of the parameter with the same name in the template. Possible values:
     - SPEED
     - HIGHQUALITY
  --tenant_project_id
    optional    string    body    example
  --thumbnail.out.bucket
    optional    string    body    OBS bucket name
  --thumbnail.out.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --thumbnail.out.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --thumbnail.out.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --thumbnail.params.amount
    optional    integer    body    A frame is considered a black frame if the proportion of black dots is greater than or equal to this value.
  --thumbnail.params.aspect_ratio
    optional    integer    body    Aspect ratio.
  --thumbnail.params.dots.[N]
    optional    array<integer>    body    Array of time points for capturing snapshots. Up to 10 time points are supported.
    
     Only one time point is supported for single snapshot capture.
  --thumbnail.params.dots_ms.[N]
    optional    array<integer>    body    Time point array of a specified time snapshot in synchronous snapshot mode, in milliseconds.
    
    For example, enter [1000] to capture the image frame at the 1000th ms position of the video. Only one time point is supported.
  --thumbnail.params.duration
    optional    integer    body    Capture duration when the sampling type is set to **TIME**. This parameter is used together with **time** and **start_time**, indicating that the first snapshot is captured at the time specified by **start_time** and snapshots are captured at the interval specified by **time** until the duration specified by this parameter elapses.
    
     Value range: [0, ToEnd] **ToEND** indicates that snapshot capture lasts until the end of the video.
    
    
     Default value: **ToEND**.
    
    
     Unit: second.
    
     > **0** indicates that snapshot capture lasts from **start_time** to the end of the video.
  --thumbnail.params.format
    optional    integer    body    Snapshot file format.
    
     The value is:
    
     1: jpg
  --thumbnail.params.frame_type
    optional    string    body    Type of the frame corresponding to a snapshot.
  --thumbnail.params.height
    optional    integer    body    Snapshot height
  --thumbnail.params.max_length
    optional    integer    body    The longest side of a snapshot. The other side of the snapshot is scaled proportionally with the longest side and input video pixel.
    
    
     Value range: [240, 3840]
    
    
     Unit: pixel
    
     >
     If this parameter, **width**, and **height** are all set, the values of **width** and **height** are used. If only this parameter is set, the value of this parameter is used.
    
     > If this parameter, **width**, and **height** are not set, the width and height of the input video are used.
  --thumbnail.params.output_filename
    optional    string    body    Snapshot file name.
    
    
     - If only one snapshot is captured (the sampling type is **DOTS** and only one time point is specified), the output file name is the specified snapshot file name.
    
    
     -
     If multiple snapshots are captured (the sampling type is **DOTS** and multiple time points are specified or the sampling type is **TIME**), an output file name is the specified snapshot file name followed by the time point, for example, **output_filename_10.jpg**.
    
    
     - If you specify the snapshots to be compressed into a TAR package, the output file name is the TAR package name.
  --thumbnail.params.start_time
    optional    integer    body    Start time if the sampling type is TIME. This parameter is used together with time.
    
     Default value: 0
    
     Unit: second
  --thumbnail.params.threshold
    optional    integer    body    A pixel value less than this value is considered a black dot.
  --thumbnail.params.time
    optional    integer    body    Interval for taking snapshots.
    
     Default value: 12
    
     Unit: second
  --thumbnail.params.type
    optional    string    body    Sampling type.
    
     Possible values:
     - **TIME**: Snapshots are captured at certain intervals.
     - **DOTS**: Snapshots are captured at specific time points. Select this type for single snapshot capture.
     - **DOTS_MS**: Snapshots are captured Specifies the millisecond value at a specified time point.
    
     Default value: **TIME**.
  --thumbnail.params.width
    optional    integer    body    Snapshot width
  --thumbnail.tar
    optional    integer    body    Whether to compress captured snapshots to a TAR package
    
     Possible values are:
     - 0: Yes
     - 1: No
  --thumbnails.[N].out.bucket
    optional    string    body    OBS bucket name
  --thumbnails.[N].out.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --thumbnails.[N].out.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --thumbnails.[N].out.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --thumbnails.[N].params.amount
    optional    integer    body    A frame is considered a black frame if the proportion of black dots is greater than or equal to this value.
  --thumbnails.[N].params.aspect_ratio
    optional    integer    body    Aspect ratio.
  --thumbnails.[N].params.dots.[N]
    optional    array<integer>    body    Array of time points for capturing snapshots. Up to 10 time points are supported.
    
     Only one time point is supported for single snapshot capture.
  --thumbnails.[N].params.dots_ms.[N]
    optional    array<integer>    body    Time point array of a specified time snapshot in synchronous snapshot mode, in milliseconds.
    
    For example, enter [1000] to capture the image frame at the 1000th ms position of the video. Only one time point is supported.
  --thumbnails.[N].params.duration
    optional    integer    body    Capture duration when the sampling type is set to **TIME**. This parameter is used together with **time** and **start_time**, indicating that the first snapshot is captured at the time specified by **start_time** and snapshots are captured at the interval specified by **time** until the duration specified by this parameter elapses.
    
     Value range: [0, ToEnd] **ToEND** indicates that snapshot capture lasts until the end of the video.
    
    
     Default value: **ToEND**.
    
    
     Unit: second.
    
     > **0** indicates that snapshot capture lasts from **start_time** to the end of the video.
  --thumbnails.[N].params.format
    optional    integer    body    Snapshot file format.
    
     The value is:
    
     1: jpg
  --thumbnails.[N].params.frame_type
    optional    string    body    Type of the frame corresponding to a snapshot.
  --thumbnails.[N].params.height
    optional    integer    body    Snapshot height
  --thumbnails.[N].params.max_length
    optional    integer    body    The longest side of a snapshot. The other side of the snapshot is scaled proportionally with the longest side and input video pixel.
    
    
     Value range: [240, 3840]
    
    
     Unit: pixel
    
     >
     If this parameter, **width**, and **height** are all set, the values of **width** and **height** are used. If only this parameter is set, the value of this parameter is used.
    
     > If this parameter, **width**, and **height** are not set, the width and height of the input video are used.
  --thumbnails.[N].params.output_filename
    optional    string    body    Snapshot file name.
    
    
     - If only one snapshot is captured (the sampling type is **DOTS** and only one time point is specified), the output file name is the specified snapshot file name.
    
    
     -
     If multiple snapshots are captured (the sampling type is **DOTS** and multiple time points are specified or the sampling type is **TIME**), an output file name is the specified snapshot file name followed by the time point, for example, **output_filename_10.jpg**.
    
    
     - If you specify the snapshots to be compressed into a TAR package, the output file name is the TAR package name.
  --thumbnails.[N].params.start_time
    optional    integer    body    Start time if the sampling type is TIME. This parameter is used together with time.
    
     Default value: 0
    
     Unit: second
  --thumbnails.[N].params.threshold
    optional    integer    body    A pixel value less than this value is considered a black dot.
  --thumbnails.[N].params.time
    optional    integer    body    Interval for taking snapshots.
    
     Default value: 12
    
     Unit: second
  --thumbnails.[N].params.type
    optional    string    body    Sampling type.
    
     Possible values:
     - **TIME**: Snapshots are captured at certain intervals.
     - **DOTS**: Snapshots are captured at specific time points. Select this type for single snapshot capture.
     - **DOTS_MS**: Snapshots are captured Specifies the millisecond value at a specified time point.
    
     Default value: **TIME**.
  --thumbnails.[N].params.width
    optional    integer    body    Snapshot width
  --thumbnails.[N].tar
    optional    integer    body    Whether to compress captured snapshots to a TAR package
    
     Possible values are:
     - 0: Yes
     - 1: No
  --trans_template_id.[N]
    optional    array<integer>    body    Transcoding template ID. If av_parameter is not specified, this parameter is mandatory. Each transcoding output corresponds to a transcoding template ID. A maximum of nine template IDs are supported.
    
     Only the following parameters in transcoding templates can be changed:
    
     - Video bitrate, height, and width.
  --trans_template_list.[N].output.bucket
    optional    string    body    OBS bucket name
  --trans_template_list.[N].output.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --trans_template_list.[N].output.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --trans_template_list.[N].output.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --trans_template_list.[N].output_filename
    optional    string    body    Name of an output file.
  --trans_template_list.[N].template_id
    optional    integer    body    Transcoding template ID
  --user_data
    optional    string    body    Custom user data. You can call a query API or send a notification to transfer this field to users.
  --video_process.adaptation
    optional    string    body    Adaptive resolution.
    
     Possible values are:
     - SHORT: adaptive width
     - LONG: adaptive height
     - NONE: Do not adapt.
  --video_process.black_enhance.early_report
    optional    string    body    example
  --video_process.black_enhance.position
    optional    string    body    example
  --video_process.black_enhance.start_time
    optional    string    body    example
  --video_process.fill_type
    optional    string    body    Padding is the transcoding process used when the aspect ratio of the video stream differs from that of the original video. Available padding methods include:
    - stretch: which stretches each frame to fill the entire screen, may result in the transcode video being either compressed or stretched.
    - black: Keep the video aspect ratio unchanged, and fill the remaining edges with black.
    - white: Keep the video aspect ratio unchanged, and fill the remaining edges with white.
    - gauss: Apply Gaussian blur to the remaining edges of the video while maintaining its aspect ratio.
  --video_process.hls_init_count
    optional    integer    body    Number of HLS start segments. This parameter is used together with **hls_init_interval** to specify the duration of the first **hls_init_count** HLS segments.
     The value **0** indicates that there are no HLS start segments.
  --video_process.hls_init_interval
    optional    integer    body    Duration of the first **hls_init_count** HLS segments. This parameter is valid only when **hls_init_count** is not set to 0.
  --video_process.hls_segment_type
    optional    string    body    The HLS protocol slice type is supported.
    
    The values are as follows:
    - mpegts：ts slice
    - fmp4：fmp4 slicing
    
    If this parameter is not set, TS slicing is used by default.
  --video_process.hls_storage_type
    optional    string    body    Storage mode of HLS audio and video streams.
    
    - composite: Stored in the same file.
    - separate: Stored in a different file
  --video_process.rotate
    optional    integer    body    Clockwise rotation angle of a video.
    
     Possible values are:
     - 0: Do not rotate.
     - 1: Rotate a video by 90 degrees clockwise.
     - 2: Rotate a video by 180 degrees clockwise.
     - 3: Rotate a video by 270 degrees clockwise.
  --video_process.upsample
    optional    integer    body    Whether to enable low resolution-to-high resolution, for example, 480p to 720p. Possible values are:
    
     - 0: disabled.
     - 1: enabled.
  --vip_user
    optional    boolean    body    example
  --watermarks.[N].image_watermark.base
    optional    string    body    Video which the watermark is overlaid on.
    
     Possible values are:
     - input: The watermark is overlaid on the input video. The actual size of the output video is scaled proportionally based on the watermark size.
     - output: The watermark is overlaid on the output file.
  --watermarks.[N].image_watermark.dx
    optional    string    body    Horizontal offset between the start point of the watermark and the vertex of the output video.
    
    
     Possible values:
    
    
     - Integer: horizontal offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: horizontal offset ratio of the watermark start point to the video width. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video width is 1920 pixels, **dx** is set to **0.1**, and **referpos** is set to **TopRight**, the horizontal offset between the upper right corner of the watermark and the right vertex of the video is 192.
  --watermarks.[N].image_watermark.dy
    optional    string    body    Vertical offset between the start point of the watermark and the vertex of the output video.
    
    
     - Integer: vertical offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: vertical offset ratio of the watermark start point to the video height. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video height is 1080 pixels, **dy** is set to **0.1**, and **referpos** is set to **TopRight**, the vertical offset between the upper right corner of the watermark and the right vertex of the video is 108.
  --watermarks.[N].image_watermark.height
    optional    string    body    Watermark height.
    
     The value can either be a positive integer or a decimal between 0.0 and 1.0.
     - Integer: pixel value of the watermark height (unit: px)The value ranges from 8 to 4,096.
     - Decimal: ratio between the video height and watermark heightA maximum of four decimal places are supported, for example, 0.9999.
  --watermarks.[N].image_watermark.image_process
    optional    string    body    How the image watermark is processed. This parameter is used only when type is set to Image.
    
     Possible values are:
     - Original: simple scaling
     - Grayed: Turn the color image to gray.
     - Transparent: transparent
  --watermarks.[N].image_watermark.random_time_max
    optional    string    body    Maximum rotation interval time
    
    Unit: s
  --watermarks.[N].image_watermark.random_time_min
    optional    string    body    Minimum rotation interval time
    
    Unit: s
  --watermarks.[N].image_watermark.referpos
    optional    string    body    Watermark position.
    
     Possible values are:
     - TopRight: upper right corner
     - TopLeft: upper left cornerBottom
     - Right: lower right corner
     - BottomLeft: lower left corner
  --watermarks.[N].image_watermark.timeline_duration
    optional    string    body    How long the watermark lasts, which is used together with timeline_start.
    
     Its value is a digit greater than or equal to 0.
    
     Default value: ToEND
    
     ToEND indicates that the watermark lasts until the end of the video.
  --watermarks.[N].image_watermark.timeline_start
    optional    string    body    Watermark start time, which is used together with timeline_duration.
    
     Its value is a digit.
    
     Unit: s
  --watermarks.[N].image_watermark.width
    optional    string    body    Watermark width.
    
     The value can either be a positive integer or a decimal between 0.0 and 1.0.
     - Integer: pixel value of the watermark width (unit: px)The value ranges from 8 to 4,096.
     - Decimal: ratio between the video width and watermark widthA maximum of four decimal places are supported, for example, 0.9999.
  --watermarks.[N].input.bucket
    optional    string    body    OBS bucket name
  --watermarks.[N].input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --watermarks.[N].input.location
    optional    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --watermarks.[N].input.object
    optional    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --watermarks.[N].template_id
    optional    string    body    ID of a watermark template. You can call an API to create a watermark template.
  --watermarks.[N].text_context
    optional    string    body    Base64-coded text watermark.
    
     For example, if the text watermark to be added is "Test Text Watermark", the value is 5rWL6K+V5paH5a2X5rC05Y2w.
  --watermarks.[N].text_watermark.base
    optional    string    body    Video which the watermark is overlaid on.
     Possible values:
     - **input**: The watermark is overlaid on the input file. After transcoding, the size of the output file is scaled based on the aspect ratio of images.
     - **output**: The watermark is overlaid on the output file.
     Default value: **input**.
  --watermarks.[N].text_watermark.dx
    optional    string    body    Horizontal offset between the start point of the watermark and the vertex of the output video.
    
    
     Possible values:
    
    
     - Integer: horizontal offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: horizontal offset ratio of the watermark start point to the video width. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video width is 1920 pixels, **dx** is set to **0.1**, and **referpos** is set to **TopRight**, the horizontal offset between the upper right corner of the watermark and the right vertex of the video is 192.
  --watermarks.[N].text_watermark.dy
    optional    string    body    Vertical offset between the start point of the watermark and the vertex of the output video.
    
    
     - Integer: vertical offset between the watermark start point and the video vertex, in pixels. Value range: [0, 4096].
    
     - Decimal: vertical offset ratio of the watermark start point to the video height. Value range: (0, 1). Up to four decimal places are supported, for example, 0.9999. If the value contains more than four decimal places, the system automatically truncates the value to four decimal places.
    
    
     For example, if the output video height is 1080 pixels, **dy** is set to **0.1**, and **referpos** is set to **TopRight**, the vertical offset between the upper right corner of the watermark and the right vertex of the video is 108.
  --watermarks.[N].text_watermark.font_color
    optional    string    body    Font color.
    
     Possible values:
     **black**, **blue**, **white**, **green**, **red**, **yellow**, **brown**, **gold**, **pink**, **orange**, and **purple**.
  --watermarks.[N].text_watermark.font_name
    optional    string    body    Font. Only **fzyouh** is supported.
  --watermarks.[N].text_watermark.font_size
    optional    integer    body    Font size.
    
     Value range: 4 to 120
  --watermarks.[N].text_watermark.random_time_max
    optional    string    body    Maximum rotation interval time
    
    Unit: s
  --watermarks.[N].text_watermark.random_time_min
    optional    string    body    Minimum rotation interval time
    
    Unit: s
  --watermarks.[N].text_watermark.referpos
    optional    string    body    Watermark position.
    
     Possible values are:
     - TopRight: upper right corner
     - TopLeft: upper left cornerBottom
     - Right: lower right corner
     - BottomLeft: lower left corner
  --watermarks.[N].text_watermark.timeline_duration
    optional    string    body    How long the watermark lasts, which is used together with timeline_start.
    
     Its value is a digit greater than or equal to 0.
    
     Default value: ToEND
    
     ToEND indicates that the watermark lasts until the end of the video.
  --watermarks.[N].text_watermark.timeline_start
    optional    string    body    Watermark start time, which is used together with timeline_duration.
    
     Its value is a digit.
    
     Unit: s
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateTranscodingTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateTranscodingTask --skeleton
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
    "audio_process": {
      "auto_volume_setting": {
        "low_limit": "string",
        "target_value": "string"
      },
      "origin_reserve_policy": "RESERVE",
      "volume": "auto",
      "volume_expr": 0
    },
    "audio_track": {
      "left": 0,
      "right": 0,
      "type": 0
    },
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
    "crop": {
      "duration": 0
    },
    "digital_watermark": {
      "profile": "ROBUST"
    },
    "domain_name": "string",
    "encryption": {
      "dash_encrypt": {
        "algorithm": "string",
        "drm_name": "string",
        "drm_system_id": "string",
        "encrypt_audio": true,
        "iv": "string",
        "key": "string",
        "kid": "string",
        "manifest": "string",
        "pssh": "string"
      },
      "hls_encrypt": {
        "algorithm": "string",
        "iv": "string",
        "key": "string",
        "url": "string"
      },
      "multidrm": {
        "content_id": "string",
        "drm_list": [
          {}
        ],
        "emi": 0,
        "encrypt_audio": 0,
        "streaming_mode": "DASH"
      },
      "preview_duration": 0
    },
    "image_sprites": [
      {
        "output": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "output_object_name": "string",
        "params": {
          "column_count": 0,
          "fill_type": "stretch",
          "format": "jpg",
          "height": 0,
          "resolution_adaptive": "open",
          "row_count": 0,
          "sample_interval": 0,
          "sample_type": "PERCENT",
          "width": 0
        },
        "webvtt_object_name": "string"
      }
    ],
    "input": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "metadata": [
      {
        "name": "string",
        "value": "string"
      }
    ],
    "multi_audio": {
      "audio_files": [
        {
          "input": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "tracks_info": [
            {
              "channel_layout": "string",
              "language": "string"
            }
          ]
        }
      ],
      "default_language": "string",
      "tracks_info": [
        {
          "channel_layout": "string",
          "language": "string"
        }
      ]
    },
    "output": {
      "bucket": "string",
      "file_name": "string",
      "location": "string",
      "object": "string"
    },
    "output_filenames": [
      {}
    ],
    "pipeline_id": "string",
    "priority": 0,
    "project_id": "string",
    "quality_enhance": {
      "normal_enhance": "normal",
      "revive": "normal",
      "sdr_to_hdr": "SDRtoHDR10",
      "video_enhance": "REGENERATION",
      "video_settings": {
        "frc": "ENABLED"
      }
    },
    "special_effect": {
      "auto_detect": "string",
      "effect_infos": [
        {
          "dx": "string",
          "dy": "string",
          "height": "string",
          "start_time": "string",
          "stop_time": "string",
          "width": "string"
        }
      ],
      "type": "Blur"
    },
    "subtitle": {
      "input": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "inputs": [
        {
          "input": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "language": "string"
        }
      ],
      "subtitle_type": 0
    },
    "system_process": {
      "append_type": "SUBTITLE",
      "dash_index": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "hls_index": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      }
    },
    "task_id": "string",
    "template_extend": {
      "audio": {
        "channels": [
          {}
        ],
        "codecs": [
          {}
        ],
        "output_policy": "transcode"
      },
      "video": {
        "preset": "SPEED"
      }
    },
    "tenant_project_id": "string",
    "thumbnail": {
      "out": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "params": {
        "amount": 0,
        "aspect_ratio": 0,
        "dots": [
          {}
        ],
        "dots_ms": [
          {}
        ],
        "duration": 0,
        "format": 0,
        "frame_type": "INTRA",
        "height": 0,
        "max_length": 0,
        "output_filename": "string",
        "start_time": 0,
        "threshold": 0,
        "time": 0,
        "type": "TIME",
        "width": 0
      },
      "tar": 0
    },
    "thumbnails": [
      {
        "out": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "params": {
          "amount": 0,
          "aspect_ratio": 0,
          "dots": [
            {}
          ],
          "dots_ms": [
            {}
          ],
          "duration": 0,
          "format": 0,
          "frame_type": "INTRA",
          "height": 0,
          "max_length": 0,
          "output_filename": "string",
          "start_time": 0,
          "threshold": 0,
          "time": 0,
          "type": "TIME",
          "width": 0
        },
        "tar": 0
      }
    ],
    "trans_template_id": [
      {}
    ],
    "trans_template_list": [
      {
        "output": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "output_filename": "string",
        "template_id": 0
      }
    ],
    "user_data": "string",
    "video_process": {
      "adaptation": "SHORT",
      "black_enhance": {
        "early_report": "on",
        "position": "string",
        "start_time": "string"
      },
      "fill_type": "stretch",
      "hls_init_count": 0,
      "hls_init_interval": 0,
      "hls_segment_type": "mpegts",
      "hls_storage_type": "composite",
      "rotate": 0,
      "upsample": 0
    },
    "vip_user": true,
    "watermarks": [
      {
        "image_watermark": {
          "base": "input",
          "dx": "string",
          "dy": "string",
          "height": "string",
          "image_process": "string",
          "random_time_max": "string",
          "random_time_min": "string",
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string",
          "width": "string"
        },
        "input": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "template_id": "string",
        "text_context": "string",
        "text_watermark": {
          "base": "input",
          "dx": "string",
          "dy": "string",
          "font_color": "string",
          "font_name": "string",
          "font_size": 0,
          "random_time_max": "string",
          "random_time_min": "string",
          "referpos": "string",
          "timeline_duration": "string",
          "timeline_start": "string"
        }
      }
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
hcloud MPC CreateTranscodingTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    integer    Task ID.
     If the returned status code is 200 OK, the value is the task ID generated after the task is accepted.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": 100211
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
