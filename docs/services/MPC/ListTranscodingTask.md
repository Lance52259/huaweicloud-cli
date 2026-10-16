# ListTranscodingTask

查询转码任务状态。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/transcodings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --x-language
    optional    string    header    客户端语言
  --end_time
    optional    string    query    结束时间
    
    格式为yyyymmddhhmmss。必须是与时区无关的UTC时间，指定task_id时该参数无效
  --page
    optional    integer    query    分页编号。查询指定“task_id”时，该参数无效。
    
    默认值：0。
  --size
    optional    integer    query    每页记录数。查询指定“task_id”时，该参数无效。
    
    取值范围：[1,100]。
    
    默认值：10。
  --start_time
    optional    string    query    起始时间
    
    格式为yyyymmddhhmmss。必须是与时区无关的UTC时间，指定task_id时该参数无效
  --status
    optional    string    query    任务执行状态。
    
    取值如下：
    - WAITING：等待启动
    - TRANSCODING：转码中
    - SUCCEEDED：转码成功
    - FAILED：转码失败
    - CANCELED：已删除
    - NEED_TO_BE_AUDIT：片源待审核
  --task_id
    optional    array<integer>    query    转码服务接受任务后产生的任务ID。一次最多10个
```

## 请求示例

1. 执行 `hcloud MPC ListTranscodingTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListTranscodingTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud MPC ListTranscodingTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_array.[N].task_id
    string    任务ID。
  task_array.[N].status
    string    任务执行状态。
  task_array.[N].progress
    integer    任务执行进度百分比, 取值范围：[0, 100]。
  task_array.[N].create_time
    string    转码任务启动时间
  task_array.[N].end_time
    string    转码任务结束时间
  task_array.[N].trans_template_id.[N]
    array<integer>    转码任务对应的转码模板ID
  task_array.[N].input.bucket
    string    OBS的bucket名称。
  task_array.[N].input.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  task_array.[N].input.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  task_array.[N].input.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  task_array.[N].output.bucket
    string    OBS的bucket名称。
  task_array.[N].output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  task_array.[N].output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  task_array.[N].output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  task_array.[N].output_file_name.[N]
    array<string>    转码生成的文件名，数组类型，可能包含多个，包含截图文件名。
  task_array.[N].user_data
    string    用户自定义数据。
  task_array.[N].error_code
    string    转码任务的返回码。
  task_array.[N].description
    string    转码任务描述，当转码出现异常时，此字段为异常的原因。
  task_array.[N].tips
    string    转码成功，但音频采样率过低时的提示。
  task_array.[N].transcode_detail.multitask_info.[N].template_id
    integer    转码模板ID。
  task_array.[N].transcode_detail.multitask_info.[N].error.error_code
    string    错误码。
  task_array.[N].transcode_detail.multitask_info.[N].error.error_msg
    string    错误描述。
  task_array.[N].transcode_detail.multitask_info.[N].output_file.duration
    integer    片源时长，单位：秒
  task_array.[N].transcode_detail.multitask_info.[N].output_file.duration_ms
    integer    片源时长，单位：毫秒
  task_array.[N].transcode_detail.multitask_info.[N].output_file.format
    string    片源格式
  task_array.[N].transcode_detail.multitask_info.[N].output_file.size
    integer    片源大小
  task_array.[N].transcode_detail.multitask_info.[N].output_file.manifest_name
    string    独立mpd索引文件名
  task_array.[N].transcode_detail.multitask_info.[N].output_file.md5
    string    视频的 md5 值。
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.width
    integer    视频宽度
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.height
    integer    视频高度
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.bitrate
    integer    视频码率，单位: kbit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.bitrate_bps
    integer    视频码率，单位: bit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.frame_rate
    integer    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.codec
    string    视频编码格式
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.dynamic_range
    string    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.peak_bitrate
    integer    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.duration
    string    视频流时长，单位：秒
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.duration_ms
    string    视频流时长，单位：毫秒
  task_array.[N].transcode_detail.multitask_info.[N].output_file.video_info.rotate
    number    视频拍摄时的选择角度，单位：度。
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].language
    string    声轨语言。
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].codec
    string    音频编码格式
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].sample
    integer    音频采样率
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].channels
    integer    音频信道
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].sky_switch
    integer    是否开启了天空音。
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].bitrate
    integer    音频码率，单位: kbit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].bitrate_bps
    integer    音频码率，单位: bit/s
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].volume_adjust
    string    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].volume
    string    输出的音频平均音量
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].file_size
    integer    媒体流文件大小，单位kb
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].duration
    string    音频流时长，单位：秒
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].duration_ms
    string    音频流时长，单位：毫秒
  task_array.[N].transcode_detail.multitask_info.[N].output_file.audio_info.[N].embed_video
    integer    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
  task_array.[N].transcode_detail.input_file.duration
    integer    片源时长，单位：秒
  task_array.[N].transcode_detail.input_file.duration_ms
    integer    片源时长，单位：毫秒
  task_array.[N].transcode_detail.input_file.format
    string    片源格式
  task_array.[N].transcode_detail.input_file.size
    integer    片源大小
  task_array.[N].transcode_detail.input_file.manifest_name
    string    独立mpd索引文件名
  task_array.[N].transcode_detail.input_file.md5
    string    视频的 md5 值。
  task_array.[N].transcode_detail.input_file.video_info.width
    integer    视频宽度
  task_array.[N].transcode_detail.input_file.video_info.height
    integer    视频高度
  task_array.[N].transcode_detail.input_file.video_info.bitrate
    integer    视频码率，单位: kbit/s
  task_array.[N].transcode_detail.input_file.video_info.bitrate_bps
    integer    视频码率，单位: bit/s
  task_array.[N].transcode_detail.input_file.video_info.frame_rate
    integer    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  task_array.[N].transcode_detail.input_file.video_info.codec
    string    视频编码格式
  task_array.[N].transcode_detail.input_file.video_info.dynamic_range
    string    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  task_array.[N].transcode_detail.input_file.video_info.peak_bitrate
    integer    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  task_array.[N].transcode_detail.input_file.video_info.duration
    string    视频流时长，单位：秒
  task_array.[N].transcode_detail.input_file.video_info.duration_ms
    string    视频流时长，单位：毫秒
  task_array.[N].transcode_detail.input_file.video_info.rotate
    number    视频拍摄时的选择角度，单位：度。
  task_array.[N].transcode_detail.input_file.audio_info.[N].language
    string    声轨语言。
  task_array.[N].transcode_detail.input_file.audio_info.[N].codec
    string    音频编码格式
  task_array.[N].transcode_detail.input_file.audio_info.[N].sample
    integer    音频采样率
  task_array.[N].transcode_detail.input_file.audio_info.[N].channels
    integer    音频信道
  task_array.[N].transcode_detail.input_file.audio_info.[N].sky_switch
    integer    是否开启了天空音。
  task_array.[N].transcode_detail.input_file.audio_info.[N].bitrate
    integer    音频码率，单位: kbit/s
  task_array.[N].transcode_detail.input_file.audio_info.[N].bitrate_bps
    integer    音频码率，单位: bit/s
  task_array.[N].transcode_detail.input_file.audio_info.[N].volume_adjust
    string    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  task_array.[N].transcode_detail.input_file.audio_info.[N].volume
    string    输出的音频平均音量
  task_array.[N].transcode_detail.input_file.audio_info.[N].file_size
    integer    媒体流文件大小，单位kb
  task_array.[N].transcode_detail.input_file.audio_info.[N].duration
    string    音频流时长，单位：秒
  task_array.[N].transcode_detail.input_file.audio_info.[N].duration_ms
    string    音频流时长，单位：毫秒
  task_array.[N].transcode_detail.input_file.audio_info.[N].embed_video
    integer    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
  task_array.[N].transcode_detail.replace_sub_index.[N]
    array<string>    被替换的子索引文件
  task_array.[N].thumbnail_output.bucket
    string    OBS的bucket名称。
  task_array.[N].thumbnail_output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  task_array.[N].thumbnail_output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  task_array.[N].thumbnail_output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  task_array.[N].thumbnail_outputname
    string    截图压缩包名。
  task_array.[N].pic_info.[N].pic_name
    string    截图文件名。
  task_array.[N].thumbnails_info.[N].pic_info.[N].pic_name
    string    截图文件名。
  task_array.[N].thumbnails_info.[N].output.bucket
    string    OBS的bucket名称。
  task_array.[N].thumbnails_info.[N].output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  task_array.[N].thumbnails_info.[N].output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  task_array.[N].thumbnails_info.[N].output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  task_array.[N].thumbnails_info.[N].output_name
    string    截图压缩包名。
  task_array.[N].thumbnails_info.[N].template_id
    string    子任务id
  task_array.[N].image_sprite_info.[N].row_count
    integer    雪碧图中小图的行数。
  task_array.[N].image_sprite_info.[N].column_count
    integer    雪碧图中小图的列数。
  task_array.[N].image_sprite_info.[N].total_count
    integer    雪碧图中小图数量。
  task_array.[N].image_sprite_info.[N].width
    integer    雪碧图小图宽度
  task_array.[N].image_sprite_info.[N].height
    integer    雪碧图小图高度
  task_array.[N].image_sprite_info.[N].output_image_name.[N]
    array<string>    每一张雪碧图大图的路径。
  task_array.[N].image_sprite_info.[N].output_webvtt_name
    string    雪碧图子图位置与时间关系的 WebVtt 文件路径。WebVtt 文件表明了各个雪碧图小图对应的时间点，以及在雪碧大图里的坐标位置，一般被播放器用于实现预览。
  task_array.[N].image_sprite_info.[N].output.bucket
    string    OBS的bucket名称。
  task_array.[N].image_sprite_info.[N].output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  task_array.[N].image_sprite_info.[N].output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  task_array.[N].image_sprite_info.[N].output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  task_array.[N].image_sprite_info.[N].template_id
    string    子任务id
  task_array.[N].av_parameters.[N].video.output_policy
    string    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  task_array.[N].av_parameters.[N].video.codec
    integer    视频编码格式。
    
    取值如下：
    - 1：VIDEO_CODEC_H264
    - 2：VIDEO_CODEC_H265
  task_array.[N].av_parameters.[N].video.crf
    object    视频恒定码率控制因子。
    
    取值范围为[0, 51]
  task_array.[N].av_parameters.[N].video.max_bitrate
    integer    输出最大码率，基于crf，设置max_bitrate字段才会开启ccrf
    
    取值范围：0或[40,800000]之间的整数。
    
    
    单位：kbit/s
    
    带crf时使用，参考原片的平均码率进行设置（一般为1.5倍）
  task_array.[N].av_parameters.[N].video.bitrate
    integer    输出平均码率。
    
    取值范围：0或[40,50000]之间的整数。
    
    单位：kbit/s
    
    若设置为0，则输出平均码率为自适应值。
  task_array.[N].av_parameters.[N].video.buf_size
    integer    ccrf时的缓冲区大小,建议与max_bitrate保持一致，避免编码器缓冲区溢出
    
    取值范围：0或[40,800000]之间的整数。
    
    单位：kbit
  task_array.[N].av_parameters.[N].video.profile
    integer    编码档次
    
    取值如下：
    - 1：VIDEO_PROFILE_H264_BASE
    - 2：VIDEO_PROFILE_H264_MAIN
    - 3：VIDEO_PROFILE_H264_HIGH
    - 4：VIDEO_PROFILE_H265_MAIN
  task_array.[N].av_parameters.[N].video.level
    integer    编码级别
    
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
  task_array.[N].av_parameters.[N].video.preset
    integer    编码质量等级
    
    取值如下：
    - 1：VIDEO_PRESET_SPEED，编码快速档位
    - 3：VIDEO_PRESET_HIGHQUALITY，编码高质量档位
    - 4：VIDEO_PRESET_QUALITY，编码质量档位
    - 5：VIDEO_PRESET_BALANCE，编码平衡档位
    
    默认值1。
  task_array.[N].av_parameters.[N].video.ref_frames_count
    integer    最大参考帧数。
    
    取值范围：
    - H264：[1，8]，默认值为4 。
    -	H265：固定值4。
    
    单位：帧。
  task_array.[N].av_parameters.[N].video.max_iframes_interval
    integer    I帧最大间隔
    
    取值范围：[2，10]。
    
    默认值：5。
    
    单位：秒。
  task_array.[N].av_parameters.[N].video.bframes_count
    integer    最大B帧间隔。
    
    取值范围：
    - H264：[0，7]，默认值为4。
    - H265：[0，7]，默认值为7。
    
    单位：帧。
  task_array.[N].av_parameters.[N].video.frame_rate
    integer    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  task_array.[N].av_parameters.[N].video.frame_rate_float
    number    帧率。
    
    取值范围：0或[5,60]，0表示自适应。
    
    单位：帧每秒。
    
    > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  task_array.[N].av_parameters.[N].video.sync_timestamp
    boolean    降帧率时是否同步调整时间戳 在配置降帧率场景下有效。
    
    取值范围：
    
    - false：不调整时间戳
    - true：根据 frame_rate 配置的帧率，重新计算时间戳
  task_array.[N].av_parameters.[N].video.width
    integer    视频宽度（单位：像素）
    
    - H264：范围[32,4096]，必须为2的倍数
    - H265：范围[320,4096]，必须是4的倍数
  task_array.[N].av_parameters.[N].video.height
    integer    视频高度（单位：像素）
    
    - H264：范围[32,2880]，必须为2的倍数
    - H265：范围[240,2880] ，必须是4的倍数
  task_array.[N].av_parameters.[N].video.aspect_ratio
    integer    纵横比（保留，图像缩放方式）
    
    - 0：自适应（保持原有宽高比）
    - 1：补黑边（16:9）
    - 2：裁黑边（18:9）
  task_array.[N].av_parameters.[N].video.black_cut
    integer    黑边剪裁类型
    
    - 0：不开启黑边剪裁
    - 1：开启黑边剪裁，低复杂度算法，针对长视频（>5分钟）
    - 2：开启黑边剪裁，高复杂度算法，针对短视频（<=5分钟）
  task_array.[N].av_parameters.[N].video.GOP_structure
    boolean    GOP类型（暂不开放）
    - 0: Closed (Default)
    - 1:Open
  task_array.[N].av_parameters.[N].video.sr_factor
    string    超分倍数
    
    取值如下：
    - 2：两倍超分
  task_array.[N].av_parameters.[N].video.stream_name
    string    流名称
  task_array.[N].av_parameters.[N].audio.output_policy
    string    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  task_array.[N].av_parameters.[N].audio.codec
    integer    音频编码格式。
    
    取值如下：
    
    - 1：AAC格式。
    - 2：HEAAC1格式 。
    - 3：HEAAC2格式。
    - 4：MP3格式 。
  task_array.[N].av_parameters.[N].audio.sample_rate
    integer    音频采样率。
    
    取值如下：
    
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050（22050Hz）
    - 3：AUDIO_SAMPLE_32000（32000Hz）
    - 4：AUDIO_SAMPLE_44100（44100Hz）
    - 5：AUDIO_SAMPLE_48000（48000Hz）
    - 6：AUDIO_SAMPLE_96000（96000Hz）
  task_array.[N].av_parameters.[N].audio.bitrate
    integer    音频码率。
    
    取值范围：0或[8,1000]。
    
    单位：kbit/s。
  task_array.[N].av_parameters.[N].audio.channels
    integer    声道数。
    
    取值如下：
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
    - 6：AUDIO_CHANNELS_5_1
  task_array.[N].av_parameters.[N].common.QDS
    boolean    QDS开关
    0：关闭（当前默认关闭）
    1：开启
  task_array.[N].av_parameters.[N].common.PVC
    boolean    是否开启高清低码功能。
    
    取值如下：
    - false：关闭。
    - true：开启。
  task_array.[N].av_parameters.[N].common.PVC_version
    string    PVC版本（PVC开启时，此字段才生效）
    “2.0_normal”：感知编码2.0（降码率30%~40%）
    “2.0_high”：感知编码2.0+画质增强
  task_array.[N].av_parameters.[N].common.PVC_strength
    string    PVC感知编码强度（PVC开启时，此字段才生效），默认取值 “100”
    “100”：主观质量不变
    “70”：主观质量适当下降
  task_array.[N].av_parameters.[N].common.hls_interval
    integer    HLS分片间隔，仅封装类型“pack_type”取值为1或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  task_array.[N].av_parameters.[N].common.dash_interval
    integer    DASH间隔，仅封装类型“pack_type”取值为2或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  task_array.[N].av_parameters.[N].common.pack_type
    integer    封装类型。
    
    取值如下：
    - 1：HLS
    - 2：DASH
    - 3：HLS+DASH
    - 4：MP4
    - 5：MP3
    - 6：ADTS
    
    > pack_type设置为5和6时，不能设置视频参数。
  task_array.[N].av_parameters.[N].output.bucket
    string    OBS的bucket名称。
  task_array.[N].av_parameters.[N].output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  task_array.[N].av_parameters.[N].output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  task_array.[N].av_parameters.[N].output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  task_array.[N].av_parameters.[N].output_filename
    string    输出文件名
  task_array.[N].additional_manifests.[N].manifest_name_modifier
    string    定制的索引后缀名
  task_array.[N].additional_manifests.[N].selected_outputs.[N]
    array<string>    选择的流名称
  task_array.[N].metadata.[N].name
    string    metadata名称
  task_array.[N].metadata.[N].value
    string    metadata值
  is_truncated
    integer    查询结果是否被截取。
    - 1：表示被截取，即还有结果未被返回，可以通过设置page和size参数继续查询。
    - 0：表示未被截取，即所有结果已被返回。
  total
    integer    查询结果的数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
