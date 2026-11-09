# CreateTranscodingTask

新建转码任务可以将视频进行转码，并在转码过程中压制水印、视频截图等。视频转码前需要配置转码模板。
待转码的音视频需要存储在与媒体处理服务同区域的OBS桶中，且该OBS桶已授权。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/transcodings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --x-vod-projectId
    optional    string    header    VOD调用MPC携带的客户projectId
  --output.bucket
    required    string    body    OBS的bucket名称。
  --output.location
    required    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --output.object
    required    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --additional_manifests.[N].manifest_name_modifier
    optional    string    body    定制的索引后缀名
  --additional_manifests.[N].selected_outputs.[N]
    optional    array<string>    body    选择的流名称
  --audio_process.auto_volume_setting.low_limit
    optional    string    body    调节下限，当平均音量低于该值时，进行调节。取值范围：[-30,-10]。
  --audio_process.auto_volume_setting.target_value
    optional    string    body    音量调节目标值，当平均音量低于low_limit时，将调整到volume_target音量。取值范围：[-30,-10]。
  --audio_process.origin_reserve_policy
    optional    string    body    源音频的保留策略，RESERVE时保留源音频，输出两种音频文件，DISCARD时不保留源音频。（保留源音频只支持DASH格式，其他格式采取不保留源音频策略）。
  --audio_process.volume
    optional    string    body    音量调整方式：
    - auto：表示自动调整音量。
    - dynamic：表示人为调整，需设定音量调整幅值。
  --audio_process.volume_expr
    optional    integer    body    音量调整幅值，需指定volume为dynamic。
    
    取值范围：[-15,15]
    
    单位：dB
  --audio_track.left
    optional    integer    body    选取左声道所在的音轨编号。
  --audio_track.right
    optional    integer    body    选取右声道所在的音轨编号。
  --audio_track.type
    optional    integer    body    音轨选取方式。
    - 0：默认选取
    - 1：手动选择
  --av_parameters.[N].audio.bitrate
    optional    integer    body    音频码率。
    
    取值范围：0或[8,1000]。
    
    单位：kbit/s。
  --av_parameters.[N].audio.channels
    optional    integer    body    声道数。
    
    取值如下：
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
    - 6：AUDIO_CHANNELS_5_1
  --av_parameters.[N].audio.codec
    optional    integer    body    音频编码格式。
    
    取值如下：
    
    - 1：AAC格式。
    - 2：HEAAC1格式 。
    - 3：HEAAC2格式。
    - 4：MP3格式 。
  --av_parameters.[N].audio.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --av_parameters.[N].audio.sample_rate
    optional    integer    body    音频采样率。
    
    取值如下：
    
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050（22050Hz）
    - 3：AUDIO_SAMPLE_32000（32000Hz）
    - 4：AUDIO_SAMPLE_44100（44100Hz）
    - 5：AUDIO_SAMPLE_48000（48000Hz）
    - 6：AUDIO_SAMPLE_96000（96000Hz）
  --av_parameters.[N].common.PVC
    optional    boolean    body    是否开启高清低码功能。
    
    取值如下：
    - false：关闭。
    - true：开启。
  --av_parameters.[N].common.PVC_strength
    optional    string    body    PVC感知编码强度（PVC开启时，此字段才生效），默认取值 “100”
    “100”：主观质量不变
    “70”：主观质量适当下降
  --av_parameters.[N].common.PVC_version
    optional    string    body    PVC版本（PVC开启时，此字段才生效）
    “2.0_normal”：感知编码2.0（降码率30%~40%）
    “2.0_high”：感知编码2.0+画质增强
  --av_parameters.[N].common.QDS
    optional    boolean    body    QDS开关
    0：关闭（当前默认关闭）
    1：开启
  --av_parameters.[N].common.dash_interval
    optional    integer    body    DASH间隔，仅封装类型“pack_type”取值为2或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --av_parameters.[N].common.hls_interval
    optional    integer    body    HLS分片间隔，仅封装类型“pack_type”取值为1或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --av_parameters.[N].common.pack_type
    optional    integer    body    封装类型。
    
    取值如下：
    - 1：HLS
    - 2：DASH
    - 3：HLS+DASH
    - 4：MP4
    - 5：MP3
    - 6：ADTS
    
    > pack_type设置为5和6时，不能设置视频参数。
  --av_parameters.[N].output.bucket
    optional    string    body    OBS的bucket名称。
  --av_parameters.[N].output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --av_parameters.[N].output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --av_parameters.[N].output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --av_parameters.[N].output_filename
    optional    string    body    输出文件名
  --av_parameters.[N].video.GOP_structure
    optional    boolean    body    GOP类型（暂不开放）
    - 0: Closed (Default)
    - 1:Open
  --av_parameters.[N].video.aspect_ratio
    optional    integer    body    纵横比（保留，图像缩放方式）
    
    - 0：自适应（保持原有宽高比）
    - 1：补黑边（16:9）
    - 2：裁黑边（18:9）
  --av_parameters.[N].video.bframes_count
    optional    integer    body    最大B帧间隔。
    
    取值范围：
    - H264：[0，7]，默认值为4。
    - H265：[0，7]，默认值为7。
    
    单位：帧。
  --av_parameters.[N].video.bitrate
    optional    integer    body    输出平均码率。
    
    取值范围：0或[40,50000]之间的整数。
    
    单位：kbit/s
    
    若设置为0，则输出平均码率为自适应值。
  --av_parameters.[N].video.black_cut
    optional    integer    body    黑边剪裁类型
    
    - 0：不开启黑边剪裁
    - 1：开启黑边剪裁，低复杂度算法，针对长视频（>5分钟）
    - 2：开启黑边剪裁，高复杂度算法，针对短视频（<=5分钟）
  --av_parameters.[N].video.buf_size
    optional    integer    body    ccrf时的缓冲区大小,建议与max_bitrate保持一致，避免编码器缓冲区溢出
    
    取值范围：0或[40,800000]之间的整数。
    
    单位：kbit
  --av_parameters.[N].video.codec
    optional    integer    body    视频编码格式。
    
    取值如下：
    - 1：VIDEO_CODEC_H264
    - 2：VIDEO_CODEC_H265
  --av_parameters.[N].video.crf
    optional    object    body    视频恒定码率控制因子。
    
    取值范围为[0, 51]
  --av_parameters.[N].video.frame_rate
    optional    integer    body    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --av_parameters.[N].video.frame_rate_float
    optional    number    body    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --av_parameters.[N].video.height
    optional    integer    body    视频高度（单位：像素）
    
    - H264：范围[32,2880]，必须为2的倍数
    - H265：范围[240,2880] ，必须是4的倍数
  --av_parameters.[N].video.level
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
  --av_parameters.[N].video.max_bitrate
    optional    integer    body    输出最大码率，基于crf，设置max_bitrate字段才会开启ccrf
    
    取值范围：0或[40,800000]之间的整数。
    
    
    单位：kbit/s
    
    带crf时使用，参考原片的平均码率进行设置（一般为1.5倍）
  --av_parameters.[N].video.max_iframes_interval
    optional    integer    body    I帧最大间隔
    
    取值范围：[2，10]。
    
    默认值：5。
    
    单位：秒。
  --av_parameters.[N].video.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --av_parameters.[N].video.preset
    optional    integer    body    编码质量等级
    
    取值如下：
    - 1：VIDEO_PRESET_SPEED，编码快速档位
    - 3：VIDEO_PRESET_HIGHQUALITY，编码高质量档位
    - 4：VIDEO_PRESET_QUALITY，编码质量档位
    - 5：VIDEO_PRESET_BALANCE，编码平衡档位
    
    默认值1。
  --av_parameters.[N].video.profile
    optional    integer    body    编码档次
    
    取值如下：
    - 1：VIDEO_PROFILE_H264_BASE
    - 2：VIDEO_PROFILE_H264_MAIN
    - 3：VIDEO_PROFILE_H264_HIGH
    - 4：VIDEO_PROFILE_H265_MAIN
  --av_parameters.[N].video.ref_frames_count
    optional    integer    body    最大参考帧数。
    
    取值范围：
    - H264：[1，8]，默认值为4 。
    -	H265：固定值4。
    
    单位：帧。
  --av_parameters.[N].video.sr_factor
    optional    string    body    超分倍数
    
    取值如下：
    - 2：两倍超分
  --av_parameters.[N].video.stream_name
    optional    string    body    流名称
  --av_parameters.[N].video.sync_timestamp
    optional    boolean    body    降帧率时是否同步调整时间戳 在配置降帧率场景下有效。
    
    取值范围：
    
    - false：不调整时间戳
    - true：根据 frame_rate 配置的帧率，重新计算时间戳
  --av_parameters.[N].video.width
    optional    integer    body    视频宽度（单位：像素）
    
    - H264：范围[32,4096]，必须为2的倍数
    - H265：范围[320,4096]，必须是4的倍数
  --crop.duration
    optional    integer    body    截取的视频时长。
    
    单位：秒
    
    从0秒开始算起
  --digital_watermark.profile
    optional    string    body    数字水印属性。
    - ROBUST：水印鲁棒性最高
    - MEDIUM：水印鲁棒性和视频质量折中(默认，暂时只支持该选项)
    - QUALITY：视频质量最好
    - MEZZ：具有最高感官质量的水印
    - CAMCORDING：最强大的水印配置文件，支持摄录攻击
  --domain_name
    optional    string    body    租户域名
  --encryption.hls_encrypt.algorithm
    optional    string    body    加密算法。
    - AES-128-CTR
    - AES-128-CBC
    - SM4CBC
    
    默认值：AES-128-CTR
  --encryption.hls_encrypt.iv
    optional    string    body    初始向量，base64binary，随机数
  --encryption.hls_encrypt.key
    optional    string    body    内容加密秘钥
  --encryption.hls_encrypt.url
    optional    string    body    秘钥获取服务的地址
  --encryption.multidrm.content_id
    optional    string    body    唯一标识
  --encryption.multidrm.drm_list.[N]
    optional    array<string>    body    HLS视频加密控制参数。
    
    取值如下：
    - PLAYREADY
    - CHINA_DRM
    - WIDEVINE
  --encryption.multidrm.emi
    optional    integer    body    定义加密方式。
    
    取值如下：
    - 16418(AES-128,CBC)
    - 16420(AES-128,CTR)
    - 16422(SM4CBC)
  --encryption.multidrm.encrypt_audio
    optional    integer    body    音频加密开关。
    
    取值如下：
    - 0：标识音频不加密。
    - 1：标识音频加密。
    
    默认值：0。
    该参数只对dash有效。
  --encryption.multidrm.streaming_mode
    optional    string    body    定义数据流的类型，取值为DASH或HLS
  --encryption.preview_duration
    optional    integer    body    加密预览时长, 单位秒(S), 0 - preview_duration之间的内容不加密
  --image_sprites.[N].output.bucket
    optional    string    body    OBS的bucket名称。
  --image_sprites.[N].output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --image_sprites.[N].output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --image_sprites.[N].output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --image_sprites.[N].output_object_name
    optional    string    body    截取雪碧图后，雪碧图图片文件的输出文件名，如果不填，则默认为：{inputName}_imageSprite_{雪碧图id}_{number}.{format}.{雪碧图id}和{number}从0开始递增
  --image_sprites.[N].params.column_count
    optional    integer    body    雪碧图中小图的列数，行数*列数不得超过 100。
  --image_sprites.[N].params.fill_type
    optional    string    body    填充方式，当视频流配置宽高参数与原始视频的宽高比不一致时，对转码的处理方式，即为“填充”。可选填充方式：
    - stretch：拉伸，对每一帧进行拉伸，填满整个画面，可能导致转码后的视频被“压扁“或者“拉长“；
    - black：留黑，保持视频宽高比不变，边缘剩余部分使用黑色填充。
    - white：留白，保持视频宽高比不变，边缘剩余部分使用白色填充。
  --image_sprites.[N].params.format
    optional    string    body    图片格式，取值为 jpg、png。默认为 jpg。
  --image_sprites.[N].params.height
    optional    integer    body    雪碧图中小图的高度（或短边）的最大值，取值范围：0 和 [96, 4096]，单位：px。
    - 当 Width、Height 均为 0，则分辨率同源；
    - 当 Width 为 0，Height 非 0，则 Width 按比例缩放；
    - 当 Width 非 0，Height 为 0，则 Height 按比例缩放；
    - 当 Width、Height 均非 0，则分辨率按用户指定。
  --image_sprites.[N].params.resolution_adaptive
    optional    string    body    分辨率自适应，可选值：
    - open：开启，此时，Width 代表视频的长边，Height 表示视频的短边；
    - close：关闭，此时，Width 代表视频的宽度，Height 表示视频的高度。
  --image_sprites.[N].params.row_count
    optional    integer    body    雪碧图中小图的行数，行数*列数不得超过 100。
  --image_sprites.[N].params.sample_interval
    optional    integer    body    采样间隔。
    -当 sample_type 为 PERCENT 时，指定采样间隔的百分比，范围(0,100]。
    -当 sample_type 为 TIME 时，指定采样间隔的时间，单位为秒,范围(0,360000]。
  --image_sprites.[N].params.sample_type
    optional    string    body    采样类型，取值：
    - PERCENT：按百分比
    - TIME：按时间间隔
  --image_sprites.[N].params.width
    optional    integer    body    雪碧图中小图的宽度（或长边）的最大值，取值范围：0 和 [96, 4096]，单位：px。
    - 当 width、height 均为 0，则分辨率同源；
    - 当 width 为 0，Height 非 0，则 Width 按比例缩放；
    - 当 width 非 0，Height 为 0，则 Height 按比例缩放；
    - 当 width、Height 均非 0，则分辨率按用户指定
  --image_sprites.[N].webvtt_object_name
    optional    string    body    截取雪碧图后，Web VTT 文件的输出路径，只能为相对路径。如果不填，则默认为相对路径：{inputName}_imageSprite_{雪碧图_id}.vtt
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
  --metadata.[N].name
    optional    string    body    metadata名称
  --metadata.[N].value
    optional    string    body    metadata值
  --multi_audio.audio_files.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --multi_audio.audio_files.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --multi_audio.audio_files.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --multi_audio.audio_files.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --multi_audio.audio_files.[N].tracks_info.[N].channel_layout
    optional    string    body    音频轨的声道layout
  --multi_audio.audio_files.[N].tracks_info.[N].language
    optional    string    body    音频轨对应语言描述
  --multi_audio.default_language
    optional    string    body    默认语言
  --multi_audio.tracks_info.[N].channel_layout
    optional    string    body    音频轨的声道layout
  --multi_audio.tracks_info.[N].language
    optional    string    body    音频轨对应语言描述
  --output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --output_filenames.[N]
    optional    array<string>    body    输出文件名称，每一路转码输出对应一个名称，需要与转码模板ID数组的顺序对应。
    
    - 若设置该参数，表示输出文件按该参数命名。
    - 若不设置该参数，表示输出文件按默认方式命名。
  --pipeline_id
    optional    string    body    -
  --priority
    optional    integer    body    任务优先级，取值如下：
    - 9代表高优先级。
    - 6代表中优先级，默认为6。
    
    暂时只支持6和9。
  --project_id
    optional    string    body    项目ID
  --quality_enhance.normal_enhance
    optional    string    body    针对一般质量、无明显问题的普通片源，通过增强、锐化等技术明显提升主观效果。单纯该处理操作前后，分辨率、帧率等参数不发生变化。
    可和old_repair、super_resolution、super_framerate、SDRToHDR组合使用。
  --quality_enhance.revive
    optional    string    body    针对旧片、老片，画质主观质量比较低的片源，通过降噪、去压缩失真等视频增强技术，提升画质主观效果。
  --quality_enhance.sdr_to_hdr
    optional    string    body    超动态范围，提升视频动态范围，明显提升片源动态范围。单纯该处理操作前后，分辨率、帧率等参数不发生变化，动态范围、色域范围、码率发生变化。
    可和normal_ enhance组合使用。 取值范围：
    - SDRtoHDR10 ：转换模式1，为标准模式
    - SDRtoHDRFLAT”：转换模式2，清新模式，基本不改变源片的饱和度，适用于饱和度高的SDR源片转换为HDR
  --quality_enhance.video_enhance
    optional    string    body    视频增强模式。取值范围：
    - REGENERATION， 老片修复
    - CONVERSION_SDR， 超高清转制输出SDR
    - CONVERSION_HDR， 超高清转制输出HDR
    - EFFICIENCY，效率优先的增强模式，输出SDR，增加对比度和饱和度，配置该参数时，其它参数不填
  --quality_enhance.video_settings.frc
    optional    string    body    帧率转换开关。取值范围：
    - ENABLED
    - DISABLED
  --special_effect.auto_detect
    optional    string    body    On：表示自动检测特效处理的参数信息，如水印的时间、位置信息等，无需输入参数信息effectinfos
    OFF：表示需输入特效处理的相关参数信息effectinfos
  --special_effect.effect_infos.[N].dx
    optional    string    body    相对视频源左上角顶点的水平偏移位置坐标。整数型表示像素值，范围[0,4096]，单位px
  --special_effect.effect_infos.[N].dy
    optional    string    body    相对视频源左上角顶点的垂直偏移位置坐标。整数型表示像素值，范围[0,4096]，单位px
  --special_effect.effect_infos.[N].height
    optional    string    body    特效区域的高。整数型表示像素值，范围(0,4096]，单位px
  --special_effect.effect_infos.[N].start_time
    optional    string    body    特效处理开始时间点，单位：秒，精确到小数点后4位
  --special_effect.effect_infos.[N].stop_time
    optional    string    body    特效处理结束时间点，单位：秒，精确到小数点后4位
  --special_effect.effect_infos.[N].width
    optional    string    body    特效区域的宽。整数型表示像素值，范围(0,4096]，单位px
  --special_effect.type
    optional    string    body    特效处理类型。取值：
    Blur（水印模糊化）
    Mosaic（水印打马赛克，暂不支持）
    Replace（替换，暂不支持）
  --subtitle.input.bucket
    optional    string    body    OBS的bucket名称。
  --subtitle.input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --subtitle.input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --subtitle.input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --subtitle.inputs.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --subtitle.inputs.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --subtitle.inputs.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --subtitle.inputs.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --subtitle.inputs.[N].language
    optional    string    body    语言标签。
  --subtitle.subtitle_type
    optional    integer    body    字幕类型。取值如下：
    
    - 0，表示不输出字幕
    - 1，表示外部字幕文件嵌入视频流
    - 2，表示输出WebVTT格式字幕
  --system_process.append_type
    optional    string    body    追加转码类型。
    
    取值如下：
    - SUBTITLE：追加字幕
    - AUDIO：追加音频
    - VIDEO：追加视频（原有追加新分辨率视频）
  --system_process.dash_index.bucket
    optional    string    body    OBS的bucket名称。
  --system_process.dash_index.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --system_process.dash_index.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --system_process.dash_index.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --system_process.hls_index.bucket
    optional    string    body    OBS的bucket名称。
  --system_process.hls_index.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --system_process.hls_index.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --system_process.hls_index.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --task_id
    optional    string    body    任务Id
  --template_extend.audio.channels.[N]
    optional    array<string>    body    声道列表。用来覆盖模板组中的同名字段，如果不配置，则以模板组中的参数为准。
  --template_extend.audio.codecs.[N]
    optional    array<string>    body    音频编码格式
  --template_extend.audio.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --template_extend.video.preset
    optional    string    body    扩展编码质量等级，用于覆盖模板中的同名参数。取值如下：
    - SPEED
    - HIGHQUALITY
  --tenant_project_id
    optional    string    body    租户Id
  --thumbnail.out.bucket
    optional    string    body    OBS的bucket名称。
  --thumbnail.out.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --thumbnail.out.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --thumbnail.out.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --thumbnail.params.amount
    optional    integer    body    黑点比例大于等于此值认为是黑帧。
  --thumbnail.params.aspect_ratio
    optional    integer    body    纵横比。
  --thumbnail.params.dots.[N]
    optional    array<integer>    body    指定时间截图时的时间点数组，最多支持10个。
  --thumbnail.params.dots_ms.[N]
    optional    array<integer>    body    同步截图下，指定时间截图的时间点数组，单位毫秒
    
    例如输入[1000]，截取视频第1000毫秒位置的图像帧，仅支持一个时间点
  --thumbnail.params.duration
    optional    integer    body    采样类型为“TIME”模式的持续时间，和“time”、“start_time”配合使用，表示从视频文件的第“start_time”开始，持续时间为“duration”，每间隔“time”生成一张截图。
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值： ToEND。
    
    单位：秒。
    > “duration”必须大于等0，若设置为0，则截图持续时间从“start_time”到视频结束。
  --thumbnail.params.format
    optional    integer    body    截图文件格式。
    
    取值如下：
    
    1：表示jpg格式
  --thumbnail.params.frame_type
    optional    string    body    截图的帧类型
  --thumbnail.params.height
    optional    integer    body    图片高度
    
    取值范围：(96,2160]
    
    单位：px
  --thumbnail.params.max_length
    optional    integer    body    截图最长边的尺寸。宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
    
    
    取值范围：[240,3840]
    
    默认值：480
    
    单位：像素
    
    >
    该参数和width/height选择使用，以width/height优先，若width/height都不等于0，则图片尺寸按width/height得出；反之，则图片尺寸按
    max_length 得出。
    
    > 若该参数和width/height都未选择，则按源片源宽高输出截图
  --thumbnail.params.output_filename
    optional    string    body    截图输出文件名。
    
    - 如果只抽一张图（即：按DOTS方式，指定1个时间点）则按该指定文件名输出图片。
    
    - 如果抽多张图（即：按DOTS方式指定多个时间点或按TIME间隔截图）则输出图片名在该指定文件名基础上在增加时间点（示例：output_filename_10.jpg）。
    
    - 如果指定了压缩抽帧图片生成tar包，则tar包按该指定文件名输出。
  --thumbnail.params.start_time
    optional    integer    body    采样类型为“TIME”模式的开始时间，和“time”配合使用。
    
    默认值：0。
    
    单位：秒。
  --thumbnail.params.threshold
    optional    integer    body    像素值小于此值认为是黑点。
  --thumbnail.params.time
    optional    integer    body    采样截图的时间间隔值。
    
    默认值：12。
    
    单位：秒
  --thumbnail.params.type
    optional    string    body    采样类型。
    
    取值如下：
    - "TIME"：根据时间间隔采样截图。
    - "DOTS"：指定时间点截图。选择同步截图时，需指定此类型。
    - "DOTS_MS"：同步截图指定时间点毫秒值。
    
    默认值："TIME"
  --thumbnail.params.width
    optional    integer    body    图片宽度
    
    取值范围：(96,3840]
    
    单位：px
  --thumbnail.tar
    optional    integer    body    是否压缩抽帧图片生成tar包
    - 0：表示压缩
    - 1：表示不压缩
  --thumbnails.[N].out.bucket
    optional    string    body    OBS的bucket名称。
  --thumbnails.[N].out.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --thumbnails.[N].out.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --thumbnails.[N].out.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --thumbnails.[N].params.amount
    optional    integer    body    黑点比例大于等于此值认为是黑帧。
  --thumbnails.[N].params.aspect_ratio
    optional    integer    body    纵横比。
  --thumbnails.[N].params.dots.[N]
    optional    array<integer>    body    指定时间截图时的时间点数组，最多支持10个。
  --thumbnails.[N].params.dots_ms.[N]
    optional    array<integer>    body    同步截图下，指定时间截图的时间点数组，单位毫秒
    
    例如输入[1000]，截取视频第1000毫秒位置的图像帧，仅支持一个时间点
  --thumbnails.[N].params.duration
    optional    integer    body    采样类型为“TIME”模式的持续时间，和“time”、“start_time”配合使用，表示从视频文件的第“start_time”开始，持续时间为“duration”，每间隔“time”生成一张截图。
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值： ToEND。
    
    单位：秒。
    > “duration”必须大于等0，若设置为0，则截图持续时间从“start_time”到视频结束。
  --thumbnails.[N].params.format
    optional    integer    body    截图文件格式。
    
    取值如下：
    
    1：表示jpg格式
  --thumbnails.[N].params.frame_type
    optional    string    body    截图的帧类型
  --thumbnails.[N].params.height
    optional    integer    body    图片高度
    
    取值范围：(96,2160]
    
    单位：px
  --thumbnails.[N].params.max_length
    optional    integer    body    截图最长边的尺寸。宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
    
    
    取值范围：[240,3840]
    
    默认值：480
    
    单位：像素
    
    >
    该参数和width/height选择使用，以width/height优先，若width/height都不等于0，则图片尺寸按width/height得出；反之，则图片尺寸按
    max_length 得出。
    
    > 若该参数和width/height都未选择，则按源片源宽高输出截图
  --thumbnails.[N].params.output_filename
    optional    string    body    截图输出文件名。
    
    - 如果只抽一张图（即：按DOTS方式，指定1个时间点）则按该指定文件名输出图片。
    
    - 如果抽多张图（即：按DOTS方式指定多个时间点或按TIME间隔截图）则输出图片名在该指定文件名基础上在增加时间点（示例：output_filename_10.jpg）。
    
    - 如果指定了压缩抽帧图片生成tar包，则tar包按该指定文件名输出。
  --thumbnails.[N].params.start_time
    optional    integer    body    采样类型为“TIME”模式的开始时间，和“time”配合使用。
    
    默认值：0。
    
    单位：秒。
  --thumbnails.[N].params.threshold
    optional    integer    body    像素值小于此值认为是黑点。
  --thumbnails.[N].params.time
    optional    integer    body    采样截图的时间间隔值。
    
    默认值：12。
    
    单位：秒
  --thumbnails.[N].params.type
    optional    string    body    采样类型。
    
    取值如下：
    - "TIME"：根据时间间隔采样截图。
    - "DOTS"：指定时间点截图。选择同步截图时，需指定此类型。
    - "DOTS_MS"：同步截图指定时间点毫秒值。
    
    默认值："TIME"
  --thumbnails.[N].params.width
    optional    integer    body    图片宽度
    
    取值范围：(96,3840]
    
    单位：px
  --thumbnails.[N].tar
    optional    integer    body    是否压缩抽帧图片生成tar包
    - 0：表示压缩
    - 1：表示不压缩
  --trans_template_id.[N]
    optional    array<integer>    body    转码模板ID，没带av_parameter参数时，必须带该参数，数组，每一路转码输出对应一个转码配置模板ID，最多支持9个模板ID。
    
    多个转码模板中如下参数可变，其他都必须一致：
    
    视频bitrate，height，width。
  --trans_template_list.[N].output.bucket
    optional    string    body    OBS的bucket名称。
  --trans_template_list.[N].output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --trans_template_list.[N].output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --trans_template_list.[N].output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --trans_template_list.[N].output_filename
    optional    string    body    输出文件名
  --trans_template_list.[N].template_id
    optional    integer    body    输出视频对应的模板ID
  --user_data
    optional    string    body    用户自定义数据，该字段可在查询接口或消息通知中按原内容透传给用户。
  --video_process.adaptation
    optional    string    body    长短边自适应控制字段：
    - SHORT：表示短边自适应
    - LONG：表示长边自适应
    - NONE：表示不自适应
  --video_process.black_enhance.early_report
    optional    string    body    提前反馈“疑似黑边”开关，取值为on或off。
  --video_process.black_enhance.position
    optional    string    body    参数格式：top:bottom:left:right
  --video_process.black_enhance.start_time
    optional    string    body    黑边剪裁检测起始时间
  --video_process.fill_type
    optional    string    body    adaptation为NONE时生效：
    - stretch：拉伸，对每一帧进行拉伸，填满整个画面
    - black：留黑，保持视频宽高比不变，边缘剩余部分使用黑色填充。
    - white：留白，保持视频宽高比不变，边缘剩余部分使用白色填充。
    - gauss：高斯模糊，保持视频宽高比不变，边缘剩余部分使用高斯模糊。
  --video_process.hls_init_count
    optional    integer    body    需要单独设置时长的HLS起始分片数量。与hls_init_interval配合使用，设置前面hls_init_count个HLS分片时长。
    为0表示不单独配置时长。
  --video_process.hls_init_interval
    optional    integer    body    表示前面hls_init_count个HLS分片的时长,hls_init_count不为0时，该字段才起作用。
  --video_process.hls_segment_type
    optional    string    body    HLS切片类型。
    
    取值如下所示：
    - mpegts：ts切片
    - fmp4：fmp4切片
    
    不设置默认为ts切片。
  --video_process.hls_storage_type
    optional    string    body    hls的音视频流存储方式。
    
    - composite：存储在同一个文件中。
    - separate：存储在不同的文件中
  --video_process.rotate
    optional    integer    body    视频顺时针旋转角度。
    
    - 0：表示不旋转
    - 1：表示顺时针旋转90度
    - 2：表示顺时针旋转180度
    - 3：表示顺时针旋转270度
  --video_process.upsample
    optional    integer    body    是否开启上采样，如支持从480P的片源转为720P，可取值为:
    
    - 0：表示上采样关闭，
    - 1：表示上采样开启.
  --vip_user
    optional    boolean    body    是否vip用户
  --watermarks.[N].image_watermark.base
    optional    string    body    水印叠加母体
    
    取值如下：
    - input ：水印叠加在输入片源上，转码输出后实际大小按图像等比例缩放
    - output ：水印叠加在转码输出文件上。
  --watermarks.[N].image_watermark.dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    
    设置方法有如下两种：
    
    - 整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率宽1920，设置“dx”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在水平方向上偏移距离为192。
  --watermarks.[N].image_watermark.dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    
    - 设置方法有如下两种：整数型：表示图片起点垂直偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率高的垂直偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率高1080，设置“dy”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在垂直方向上的偏移距离为108。
  --watermarks.[N].image_watermark.height
    optional    string    body    水印图片高，值有两种形式：
    - 整数型代表水印图片高的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率高的比率，范围(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].image_watermark.image_process
    optional    string    body    图片水印处理方式，type设置为Image时有效。
    
    取值如下：
    
    - Original：只做简单缩放，不做其他处理。
    - Grayed：彩色图片变灰。
    - Transparent：透明化。
  --watermarks.[N].image_watermark.random_time_max
    optional    string    body    轮转间隔时间最大值，单位：秒
  --watermarks.[N].image_watermark.random_time_min
    optional    string    body    轮转间隔时间最小值，单位：秒
  --watermarks.[N].image_watermark.referpos
    optional    string    body    水印的位置。
    
    取值如下：
    - TopRight：右上角。
    - TopLeft：左上角。
    - BottomRight：右下角。
    - BottomLeft：左下角。
  --watermarks.[N].image_watermark.timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值：ToEND。
  --watermarks.[N].image_watermark.timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
    
    取值范围：数字。
    
    单位：秒。
  --watermarks.[N].image_watermark.width
    optional    string    body    水印图片宽，值有两种形式：
    - 整数型代水印图片宽的像素值，范围[8，4096]，单位px。
    - 小数型代表相对输出视频分辨率宽的比率，范围(0,1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
  --watermarks.[N].input.bucket
    optional    string    body    OBS的bucket名称。
  --watermarks.[N].input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --watermarks.[N].input.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --watermarks.[N].input.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --watermarks.[N].template_id
    optional    string    body    水印模板。可通过新建水印模板接口创建水印模板。
  --watermarks.[N].text_context
    optional    string    body    文字水印内容，内容需做Base64编码，若类型为文字水印 (type字段为Text)，则此配置项不能为空
    
    示例：若想添加文字水印“测试文字水印”，那么Content的值为：5rWL6K+V5paH5a2X5rC05Y2w
  --watermarks.[N].text_watermark.base
    optional    string    body    水印叠加母体
    取值如下：
    - input：水印叠加在输入片源上，转码输出后实际大小按图像等比例缩放
    - output：水印叠加在转码输出文件上。
    默认值：input
  --watermarks.[N].text_watermark.dx
    optional    string    body    水印图片起点相对输出视频顶点的水平偏移量。
    
    设置方法有如下两种：
    
    - 整数型：表示图片起点水平偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率宽的水平偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率宽1920，设置“dx”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在水平方向上偏移距离为192。
  --watermarks.[N].text_watermark.dy
    optional    string    body    水印图片起点相对输出视频顶点的垂直偏移量。
    
    - 设置方法有如下两种：整数型：表示图片起点垂直偏移视频顶点的像素值，单位px。取值范围：[0，4096]
    - 小数型：表示图片起点相对于视频分辨率高的垂直偏移比率。取值范围：(0，1)，支持4位小数，如0.9999，超出部分系统自动丢弃。
    
    示例：输出视频分辨率高1080，设置“dy”为“0.1”，“referpos”为“TopRight”（右上角），则水印图片右上角到视频右顶点在垂直方向上的偏移距离为108。
  --watermarks.[N].text_watermark.font_color
    optional    string    body    字体颜色。
    目前颜色支持 black，blue，white，green，red，yellow，brown，gold，pink，orange，purple。
  --watermarks.[N].text_watermark.font_name
    optional    string    body    字体，当前支持fzyouh
  --watermarks.[N].text_watermark.font_size
    optional    integer    body    字体大小。
    
    取值范围：[4, 120]
  --watermarks.[N].text_watermark.random_time_max
    optional    string    body    轮转间隔时间最大值，单位：秒
  --watermarks.[N].text_watermark.random_time_min
    optional    string    body    轮转间隔时间最小值，单位：秒
  --watermarks.[N].text_watermark.referpos
    optional    string    body    水印的位置。
    
    取值如下：
    - TopRight：右上角。
    - TopLeft：左上角。
    - BottomRight：右下角。
    - BottomLeft：左下角。
  --watermarks.[N].text_watermark.timeline_duration
    optional    string    body    水印持续时间，与“timeline_start”配合使用。
    
    取值范围：[数字，ToEND]。“ToEND”表示持续到视频结束。
    
    默认值：ToEND。
  --watermarks.[N].text_watermark.timeline_start
    optional    string    body    水印开始时间，与“timeline_duration”配合使用。
    
    取值范围：数字。
    
    单位：秒。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC CreateTranscodingTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateTranscodingTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
      "fill_type": "string",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC CreateTranscodingTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    integer    任务ID。
    如果返回值为200 OK，为接受任务后产生的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": 100211
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
