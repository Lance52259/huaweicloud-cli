# CreateEditingJob

创建剪辑任务，用于将多个视频文件进行裁剪成多个视频分段，并且可以把这些视频分段合并成一个视频，剪切和拼接功能可以单独使用。
待剪辑的视频文件需要存储在与媒体处理服务同区域的OBS桶中，且该OBS桶已授权。

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/editing/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --clips.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --clips.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --clips.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --clips.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --clips.[N].timeline_end
    optional    string    body    剪切结束时间，单位：秒。可以有正数或者负数，正数表示从开始往后的时间点，负数表示从结尾往前的时间点。
  --clips.[N].timeline_start
    optional    string    body    剪切开始时间，单位：秒。可以有正数或者负数，正数表示从开始往后的时间点，负数表示从结尾往前的时间点。
  --concat.inputs.[N].bucket
    optional    string    body    OBS的bucket名称。
  --concat.inputs.[N].file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --concat.inputs.[N].location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --concat.inputs.[N].object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --concats.[N].av_parameters.[N].audio.bitrate
    optional    integer    body    音频码率。
    
    取值范围：0或[8,1000]。
    
    单位：kbit/s。
  --concats.[N].av_parameters.[N].audio.channels
    optional    integer    body    声道数。
    
    取值如下：
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
    - 6：AUDIO_CHANNELS_5_1
  --concats.[N].av_parameters.[N].audio.codec
    optional    integer    body    音频编码格式。
    
    取值如下：
    
    - 1：AAC格式。
    - 2：HEAAC1格式 。
    - 3：HEAAC2格式。
    - 4：MP3格式 。
  --concats.[N].av_parameters.[N].audio.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --concats.[N].av_parameters.[N].audio.sample_rate
    optional    integer    body    音频采样率。
    
    取值如下：
    
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050（22050Hz）
    - 3：AUDIO_SAMPLE_32000（32000Hz）
    - 4：AUDIO_SAMPLE_44100（44100Hz）
    - 5：AUDIO_SAMPLE_48000（48000Hz）
    - 6：AUDIO_SAMPLE_96000（96000Hz）
  --concats.[N].av_parameters.[N].common.PVC
    optional    boolean    body    是否开启高清低码功能。
    
    取值如下：
    - false：关闭。
    - true：开启。
  --concats.[N].av_parameters.[N].common.PVC_strength
    optional    string    body    PVC感知编码强度（PVC开启时，此字段才生效），默认取值 “100”
    “100”：主观质量不变
    “70”：主观质量适当下降
  --concats.[N].av_parameters.[N].common.PVC_version
    optional    string    body    PVC版本（PVC开启时，此字段才生效）
    “2.0_normal”：感知编码2.0（降码率30%~40%）
    “2.0_high”：感知编码2.0+画质增强
  --concats.[N].av_parameters.[N].common.QDS
    optional    boolean    body    QDS开关
    0：关闭（当前默认关闭）
    1：开启
  --concats.[N].av_parameters.[N].common.dash_interval
    optional    integer    body    DASH间隔，仅封装类型“pack_type”取值为2或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --concats.[N].av_parameters.[N].common.hls_interval
    optional    integer    body    HLS分片间隔，仅封装类型“pack_type”取值为1或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --concats.[N].av_parameters.[N].common.pack_type
    optional    integer    body    封装类型。
    
    取值如下：
    - 1：HLS
    - 2：DASH
    - 3：HLS+DASH
    - 4：MP4
    - 5：MP3
    - 6：ADTS
    
    > pack_type设置为5和6时，不能设置视频参数。
  --concats.[N].av_parameters.[N].output.bucket
    optional    string    body    OBS的bucket名称。
  --concats.[N].av_parameters.[N].output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --concats.[N].av_parameters.[N].output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --concats.[N].av_parameters.[N].output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --concats.[N].av_parameters.[N].output_filename
    optional    string    body    输出文件名
  --concats.[N].av_parameters.[N].video.GOP_structure
    optional    boolean    body    GOP类型（暂不开放）
    - 0: Closed (Default)
    - 1:Open
  --concats.[N].av_parameters.[N].video.aspect_ratio
    optional    integer    body    纵横比（保留，图像缩放方式）
    
    - 0：自适应（保持原有宽高比）
    - 1：补黑边（16:9）
    - 2：裁黑边（18:9）
  --concats.[N].av_parameters.[N].video.bframes_count
    optional    integer    body    最大B帧间隔。
    
    取值范围：
    - H264：[0，7]，默认值为4。
    - H265：[0，7]，默认值为7。
    
    单位：帧。
  --concats.[N].av_parameters.[N].video.bitrate
    optional    integer    body    输出平均码率。
    
    取值范围：0或[40,50000]之间的整数。
    
    单位：kbit/s
    
    若设置为0，则输出平均码率为自适应值。
  --concats.[N].av_parameters.[N].video.black_cut
    optional    integer    body    黑边剪裁类型
    
    - 0：不开启黑边剪裁
    - 1：开启黑边剪裁，低复杂度算法，针对长视频（>5分钟）
    - 2：开启黑边剪裁，高复杂度算法，针对短视频（<=5分钟）
  --concats.[N].av_parameters.[N].video.buf_size
    optional    integer    body    ccrf时的缓冲区大小,建议与max_bitrate保持一致，避免编码器缓冲区溢出
    
    取值范围：0或[40,800000]之间的整数。
    
    单位：kbit
  --concats.[N].av_parameters.[N].video.codec
    optional    integer    body    视频编码格式。
    
    取值如下：
    - 1：VIDEO_CODEC_H264
    - 2：VIDEO_CODEC_H265
  --concats.[N].av_parameters.[N].video.crf
    optional    object    body    视频恒定码率控制因子。
    
    取值范围为[0, 51]
  --concats.[N].av_parameters.[N].video.frame_rate
    optional    integer    body    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --concats.[N].av_parameters.[N].video.frame_rate_float
    optional    number    body    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --concats.[N].av_parameters.[N].video.height
    optional    integer    body    视频高度（单位：像素）
    
    - H264：范围[32,2880]，必须为2的倍数
    - H265：范围[240,2880] ，必须是4的倍数
  --concats.[N].av_parameters.[N].video.level
    optional    integer    body    编码级别
    
    取值如下：
    - 1：VIDEO_LEVEL_1_0
    - 2：VIDEO_LEVEL_1_1
    - 3：VIDEO_LEVEL_1_2
    - 4：VIDEO_LEVEL_1_3
    - 5：VIDEO_LEVEL_2_0
    - 6：VIDEO_LEVEL_2_1
    - 7：VIDEO_LEVEL_2_2
    - 8：VIDEO_LEVEL_3_0
    - 9：VIDEO_LEVEL_3_1
    - 10：VIDEO_LEVEL_3_2
    - 11：VIDEO_LEVEL_4_0
    - 12：VIDEO_LEVEL_4_1
    - 13：VIDEO_LEVEL_4_2
    - 14：VIDEO_LEVEL_5_0
    - 15：VIDEO_LEVEL_5_1
    - 16：VIDEO_LEVEL_x_x
  --concats.[N].av_parameters.[N].video.max_bitrate
    optional    integer    body    输出最大码率，基于crf，设置max_bitrate字段才会开启ccrf
    
    取值范围：0或[40,800000]之间的整数。
    
    
    单位：kbit/s
    
    带crf时使用，参考原片的平均码率进行设置（一般为1.5倍）
  --concats.[N].av_parameters.[N].video.max_iframes_interval
    optional    integer    body    I帧最大间隔
    
    取值范围：[2，10]。
    
    默认值：5。
    
    单位：秒。
  --concats.[N].av_parameters.[N].video.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --concats.[N].av_parameters.[N].video.preset
    optional    integer    body    编码质量等级
    
    取值如下：
    - 1：VIDEO_PRESET_SPEED，编码快速档位
    - 3：VIDEO_PRESET_HIGHQUALITY，编码高质量档位
    - 4：VIDEO_PRESET_QUALITY，编码质量档位
    - 5：VIDEO_PRESET_BALANCE，编码平衡档位
    
    默认值1。
  --concats.[N].av_parameters.[N].video.profile
    optional    integer    body    编码档次
    
    取值如下：
    - 1：VIDEO_PROFILE_H264_BASE
    - 2：VIDEO_PROFILE_H264_MAIN
    - 3：VIDEO_PROFILE_H264_HIGH
    - 4：VIDEO_PROFILE_H265_MAIN
  --concats.[N].av_parameters.[N].video.ref_frames_count
    optional    integer    body    最大参考帧数。
    
    取值范围：
    - H264：[1，8]，默认值为4 。
    -	H265：固定值4。
    
    单位：帧。
  --concats.[N].av_parameters.[N].video.sr_factor
    optional    string    body    超分倍数
    
    取值如下：
    - 2：两倍超分
  --concats.[N].av_parameters.[N].video.stream_name
    optional    string    body    流名称
  --concats.[N].av_parameters.[N].video.sync_timestamp
    optional    boolean    body    降帧率时是否同步调整时间戳 在配置降帧率场景下有效。
    
    取值范围：
    
    - false：不调整时间戳
    - true：根据 frame_rate 配置的帧率，重新计算时间戳
  --concats.[N].av_parameters.[N].video.width
    optional    integer    body    视频宽度（单位：像素）
    
    - H264：范围[32,4096]，必须为2的倍数
    - H265：范围[320,4096]，必须是4的倍数
  --concats.[N].image_watermark_settings.[N]
    optional    array<string>    body    水印信息。
  --concats.[N].inputs.[N].bucket
    optional    string    body    OBS的bucket名称。
  --concats.[N].inputs.[N].file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --concats.[N].inputs.[N].location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --concats.[N].inputs.[N].object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --concats.[N].output.bucket
    optional    string    body    OBS的bucket名称。
  --concats.[N].output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --concats.[N].output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --concats.[N].output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --concats.[N].trans_template_ids.[N]
    optional    array<integer>    body    拼接完成后转码对应的转码模板ID
  --edit_settings.[N].av_parameter.audio.bitrate
    optional    integer    body    音频码率。
    
    取值范围：0或[8,1000]。
    
    单位：kbit/s。
  --edit_settings.[N].av_parameter.audio.channels
    optional    integer    body    声道数。
    
    取值如下：
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
    - 6：AUDIO_CHANNELS_5_1
  --edit_settings.[N].av_parameter.audio.codec
    optional    integer    body    音频编码格式。
    
    取值如下：
    
    - 1：AAC格式。
    - 2：HEAAC1格式 。
    - 3：HEAAC2格式。
    - 4：MP3格式 。
  --edit_settings.[N].av_parameter.audio.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --edit_settings.[N].av_parameter.audio.sample_rate
    optional    integer    body    音频采样率。
    
    取值如下：
    
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050（22050Hz）
    - 3：AUDIO_SAMPLE_32000（32000Hz）
    - 4：AUDIO_SAMPLE_44100（44100Hz）
    - 5：AUDIO_SAMPLE_48000（48000Hz）
    - 6：AUDIO_SAMPLE_96000（96000Hz）
  --edit_settings.[N].av_parameter.common.PVC
    optional    boolean    body    是否开启高清低码功能。
    
    取值如下：
    - false：关闭。
    - true：开启。
  --edit_settings.[N].av_parameter.common.PVC_strength
    optional    string    body    PVC感知编码强度（PVC开启时，此字段才生效），默认取值 “100”
    “100”：主观质量不变
    “70”：主观质量适当下降
  --edit_settings.[N].av_parameter.common.PVC_version
    optional    string    body    PVC版本（PVC开启时，此字段才生效）
    “2.0_normal”：感知编码2.0（降码率30%~40%）
    “2.0_high”：感知编码2.0+画质增强
  --edit_settings.[N].av_parameter.common.QDS
    optional    boolean    body    QDS开关
    0：关闭（当前默认关闭）
    1：开启
  --edit_settings.[N].av_parameter.common.dash_interval
    optional    integer    body    DASH间隔，仅封装类型“pack_type”取值为2或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --edit_settings.[N].av_parameter.common.hls_interval
    optional    integer    body    HLS分片间隔，仅封装类型“pack_type”取值为1或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --edit_settings.[N].av_parameter.common.pack_type
    optional    integer    body    封装类型。
    
    取值如下：
    - 1：HLS
    - 2：DASH
    - 3：HLS+DASH
    - 4：MP4
    - 5：MP3
    - 6：ADTS
    
    > pack_type设置为5和6时，不能设置视频参数。
  --edit_settings.[N].av_parameter.output.bucket
    optional    string    body    OBS的bucket名称。
  --edit_settings.[N].av_parameter.output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --edit_settings.[N].av_parameter.output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --edit_settings.[N].av_parameter.output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --edit_settings.[N].av_parameter.output_filename
    optional    string    body    输出文件名
  --edit_settings.[N].av_parameter.video.GOP_structure
    optional    boolean    body    GOP类型（暂不开放）
    - 0: Closed (Default)
    - 1:Open
  --edit_settings.[N].av_parameter.video.aspect_ratio
    optional    integer    body    纵横比（保留，图像缩放方式）
    
    - 0：自适应（保持原有宽高比）
    - 1：补黑边（16:9）
    - 2：裁黑边（18:9）
  --edit_settings.[N].av_parameter.video.bframes_count
    optional    integer    body    最大B帧间隔。
    
    取值范围：
    - H264：[0，7]，默认值为4。
    - H265：[0，7]，默认值为7。
    
    单位：帧。
  --edit_settings.[N].av_parameter.video.bitrate
    optional    integer    body    输出平均码率。
    
    取值范围：0或[40,50000]之间的整数。
    
    单位：kbit/s
    
    若设置为0，则输出平均码率为自适应值。
  --edit_settings.[N].av_parameter.video.black_cut
    optional    integer    body    黑边剪裁类型
    
    - 0：不开启黑边剪裁
    - 1：开启黑边剪裁，低复杂度算法，针对长视频（>5分钟）
    - 2：开启黑边剪裁，高复杂度算法，针对短视频（<=5分钟）
  --edit_settings.[N].av_parameter.video.buf_size
    optional    integer    body    ccrf时的缓冲区大小,建议与max_bitrate保持一致，避免编码器缓冲区溢出
    
    取值范围：0或[40,800000]之间的整数。
    
    单位：kbit
  --edit_settings.[N].av_parameter.video.codec
    optional    integer    body    视频编码格式。
    
    取值如下：
    - 1：VIDEO_CODEC_H264
    - 2：VIDEO_CODEC_H265
  --edit_settings.[N].av_parameter.video.crf
    optional    object    body    视频恒定码率控制因子。
    
    取值范围为[0, 51]
  --edit_settings.[N].av_parameter.video.frame_rate
    optional    integer    body    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --edit_settings.[N].av_parameter.video.frame_rate_float
    optional    number    body    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --edit_settings.[N].av_parameter.video.height
    optional    integer    body    视频高度（单位：像素）
    
    - H264：范围[32,2880]，必须为2的倍数
    - H265：范围[240,2880] ，必须是4的倍数
  --edit_settings.[N].av_parameter.video.level
    optional    integer    body    编码级别
    
    取值如下：
    - 1：VIDEO_LEVEL_1_0
    - 2：VIDEO_LEVEL_1_1
    - 3：VIDEO_LEVEL_1_2
    - 4：VIDEO_LEVEL_1_3
    - 5：VIDEO_LEVEL_2_0
    - 6：VIDEO_LEVEL_2_1
    - 7：VIDEO_LEVEL_2_2
    - 8：VIDEO_LEVEL_3_0
    - 9：VIDEO_LEVEL_3_1
    - 10：VIDEO_LEVEL_3_2
    - 11：VIDEO_LEVEL_4_0
    - 12：VIDEO_LEVEL_4_1
    - 13：VIDEO_LEVEL_4_2
    - 14：VIDEO_LEVEL_5_0
    - 15：VIDEO_LEVEL_5_1
    - 16：VIDEO_LEVEL_x_x
  --edit_settings.[N].av_parameter.video.max_bitrate
    optional    integer    body    输出最大码率，基于crf，设置max_bitrate字段才会开启ccrf
    
    取值范围：0或[40,800000]之间的整数。
    
    
    单位：kbit/s
    
    带crf时使用，参考原片的平均码率进行设置（一般为1.5倍）
  --edit_settings.[N].av_parameter.video.max_iframes_interval
    optional    integer    body    I帧最大间隔
    
    取值范围：[2，10]。
    
    默认值：5。
    
    单位：秒。
  --edit_settings.[N].av_parameter.video.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --edit_settings.[N].av_parameter.video.preset
    optional    integer    body    编码质量等级
    
    取值如下：
    - 1：VIDEO_PRESET_SPEED，编码快速档位
    - 3：VIDEO_PRESET_HIGHQUALITY，编码高质量档位
    - 4：VIDEO_PRESET_QUALITY，编码质量档位
    - 5：VIDEO_PRESET_BALANCE，编码平衡档位
    
    默认值1。
  --edit_settings.[N].av_parameter.video.profile
    optional    integer    body    编码档次
    
    取值如下：
    - 1：VIDEO_PROFILE_H264_BASE
    - 2：VIDEO_PROFILE_H264_MAIN
    - 3：VIDEO_PROFILE_H264_HIGH
    - 4：VIDEO_PROFILE_H265_MAIN
  --edit_settings.[N].av_parameter.video.ref_frames_count
    optional    integer    body    最大参考帧数。
    
    取值范围：
    - H264：[1，8]，默认值为4 。
    -	H265：固定值4。
    
    单位：帧。
  --edit_settings.[N].av_parameter.video.sr_factor
    optional    string    body    超分倍数
    
    取值如下：
    - 2：两倍超分
  --edit_settings.[N].av_parameter.video.stream_name
    optional    string    body    流名称
  --edit_settings.[N].av_parameter.video.sync_timestamp
    optional    boolean    body    降帧率时是否同步调整时间戳 在配置降帧率场景下有效。
    
    取值范围：
    
    - false：不调整时间戳
    - true：根据 frame_rate 配置的帧率，重新计算时间戳
  --edit_settings.[N].av_parameter.video.width
    optional    integer    body    视频宽度（单位：像素）
    
    - H264：范围[32,4096]，必须为2的倍数
    - H265：范围[320,4096]，必须是4的倍数
  --edit_settings.[N].heads.[N].bucket
    optional    string    body    OBS的bucket名称。
  --edit_settings.[N].heads.[N].file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --edit_settings.[N].heads.[N].location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --edit_settings.[N].heads.[N].object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --edit_settings.[N].image_watermarks.[N]
    optional    array<string>    body    图片水印配置，会对input指定的源文件进行马赛克处理。水印设置参数里面的overlay_input字段不填
  --edit_settings.[N].mosaics.[N].dx
    optional    string    body    马赛克起点相对输出视频顶点的水平偏移量。
    
    设置方法有如下两种：
    
    - 整数型：表示马赛克起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示马赛克起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999。
    
    示例：输出视频分辨率宽1920，设置“dx”为“0.1”，“referpos”为“TopRight”（右上角），则马赛克右上角到视频右顶点在水平方向上偏移距离为192。
  --edit_settings.[N].mosaics.[N].dy
    optional    string    body    马赛克起点相对输出视频顶点的垂直偏移量。
    
    - 设置方法有如下两种：整数型：表示马赛克起点垂直偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示马赛克起点相对于视频分辨率高的垂直偏移比率。取值范围：(0，1)，支持4位小数，如0.9999。
    
    示例：输出视频分辨率高1080，设置“dy”为“0.1”，“referpos”为“TopRight”（右上角），则马赛克右上角到视频右顶点在垂直方向上的偏移距离为108。
  --edit_settings.[N].mosaics.[N].height
    optional    string    body    马赛克高，值有两种形式：
    - 整数型代表马赛克的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率高的比率，范围(0，1)，支持4位小数，如0.9999。
  --edit_settings.[N].mosaics.[N].timeline_duration
    optional    string    body    马赛克持续时间，与“timeline_start”配合使用。
    
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值：ToEND。
  --edit_settings.[N].mosaics.[N].timeline_start
    optional    string    body    马赛克开始时间，与“timeline_duration”配合使用。
    
    取值范围：数字。
    
    单位：秒。
  --edit_settings.[N].mosaics.[N].width
    optional    string    body    马赛克宽，值有两种形式：
    - 整数型代马赛克宽的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率宽的比率，范围(0,1)，支持4位小数，如0.9999。
  --edit_settings.[N].output.bucket
    optional    string    body    OBS的bucket名称。
  --edit_settings.[N].output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --edit_settings.[N].output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --edit_settings.[N].output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --edit_settings.[N].tails.[N].bucket
    optional    string    body    OBS的bucket名称。
  --edit_settings.[N].tails.[N].file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --edit_settings.[N].tails.[N].location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --edit_settings.[N].tails.[N].object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --edit_settings.[N].timeline_end
    optional    string    body    input指定源文件接受截取的时间，单位：秒。可以有正数或者负数，正数表示从开始往后的时间点，负数表示从结尾往前的时间点。
  --edit_settings.[N].timeline_start
    optional    string    body    input指定源文件开始截取的时间，单位：秒。可以有正数或者负数，正数表示从开始往后的时间点，负数表示从结尾往前的时间点
  --edit_settings.[N].trans_template_id
    optional    integer    body    转码模板id
  --edit_type.[N]
    optional    array<string>    body    剪辑任务类型。取值如下："CLIP","CONCAT","CONCATS","MIX"。
  --image_watermark_settings.[N]
    optional    array<string>    body    水印信息。
  --input.bucket
    optional    string    body    OBS的bucket名称。
  --input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --mix.inputs.[N].audio_policy
    optional    string    body    该视频采取的音频策略。DISCARD表示丢弃音频，合成的视频中不会出现该视频的音频。 RESERVE表示保留音频，合成的视频中会出现该视频音频。如果多个原视频配置了RESERVE，合成的视频文件的音频，是多个原 视频音频的混合。默认会丢弃音频。
  --mix.inputs.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --mix.inputs.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --mix.inputs.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --mix.inputs.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --mix.inputs.[N].pane_id
    optional    string    body    原视频的id,为整数类型数值字符串。用于匹配后面的布局配置。
  --mix.layout.panes.[N].height
    optional    string    body    pane_id标记的原视频，在合成视频中占的高。目前只支持小数型，范围(0,1)，表示占据合成视频高的比率。
  --mix.layout.panes.[N].pane_id
    optional    string    body    原视频的id。
  --mix.layout.panes.[N].width
    optional    string    body    pane_id标记的原视频，在合成视频中占的宽。目前只支持小数型，范围(0,1)，表示占据合成视频宽的比率。
  --mix.layout.panes.[N].x
    optional    string    body    pane_id标记的原视频起点，在合成视频中相对于左下角的水平偏移量。 目前只支持小数类型，表示相对于输出视频宽的水平偏移比率。取值范围(0,1)。
  --mix.layout.panes.[N].y
    optional    string    body    pane_id标记的原视频，在合成视频中相对于左下角的垂直偏移量。 目前只支持小数型，表示相对于输出视频高的垂直偏移比率。取值范围:(0,1)。
  --output_setting.audio.bitrate
    optional    integer    body    视频码率，单位: bit/s
  --output_setting.audio.channels
    optional    string    body    声道数。
  --output_setting.audio.codec
    optional    string    body    音频编码格式,取值有：[AAC, HEAAC, MP3]。
  --output_setting.audio.sample
    optional    integer    body    采样率, 单位: HZ
  --output_setting.format
    optional    string    body    剪切或拼接的输出封装格式。
  --output_setting.hls.interval
    optional    integer    body    切片间隔。
  --output_setting.output.bucket
    optional    string    body    OBS的bucket名称。
  --output_setting.output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --output_setting.output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --output_setting.output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --output_setting.video.bitrate
    optional    integer    body    视频码率，单位: bit/s
  --output_setting.video.codec
    optional    string    body    视频频编码格式。
  --output_setting.video.frame_rate
    optional    integer    body    帧率。
  --output_setting.video.height
    optional    integer    body    视频高度。
  --output_setting.video.reference
    optional    string    body    剪辑输出视频参数的参照物。取值如下： - MAX，以输入片源中最大分辨率的视频参数作为输出参照。 - MIN，以输入片源中最小分辨率的视频参数作为输出参照。 - CUSTOM，自定义视频输出参数，使用该参数时，所有视频参数必填。- SHORT_HEIGHT_SHORT_WIDTH，当edit_type为MIX时，只能使用该值。
  --output_setting.video.width
    optional    integer    body    视频宽度。
  --user_data
    optional    string    body    用户自定义数据。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC CreateEditingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateEditingJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC CreateEditingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    接受任务后产生的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
