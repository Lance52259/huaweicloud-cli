# CreateTemplateGroup

新建转码模板组，最多支持一进六出。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/template_group/transcodings`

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
  --name
    required    string    body    模板组名称
  --audio.bitrate
    optional    integer    body    音频码率。
    
    取值范围：0或[8,1000]。
    
    单位：kbit/s。
  --audio.channels
    optional    integer    body    声道数。
    
    取值如下：
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
    - 6：AUDIO_CHANNELS_5_1
  --audio.codec
    optional    integer    body    音频编码格式。
    
    取值如下：
    
    - 1：AAC格式。
    - 2：HEAAC1格式 。
    - 3：HEAAC2格式。
    - 4：MP3格式 。
  --audio.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --audio.sample_rate
    optional    integer    body    音频采样率。
    
    取值如下：
    
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050（22050Hz）
    - 3：AUDIO_SAMPLE_32000（32000Hz）
    - 4：AUDIO_SAMPLE_44100（44100Hz）
    - 5：AUDIO_SAMPLE_48000（48000Hz）
    - 6：AUDIO_SAMPLE_96000（96000Hz）
  --common.PVC
    optional    boolean    body    是否开启高清低码功能。
    
    取值如下：
    - false：关闭。
    - true：开启。
  --common.PVC_strength
    optional    string    body    PVC感知编码强度（PVC开启时，此字段才生效），默认取值 “100”
    “100”：主观质量不变
    “70”：主观质量适当下降
  --common.PVC_version
    optional    string    body    PVC版本（PVC开启时，此字段才生效）
    “2.0_normal”：感知编码2.0（降码率30%~40%）
    “2.0_high”：感知编码2.0+画质增强
  --common.QDS
    optional    boolean    body    QDS开关
    0：关闭（当前默认关闭）
    1：开启
  --common.dash_interval
    optional    integer    body    DASH间隔，仅封装类型“pack_type”取值为2或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --common.hls_interval
    optional    integer    body    HLS分片间隔，仅封装类型“pack_type”取值为1或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  --common.pack_type
    optional    integer    body    封装类型。
    
    取值如下：
    - 1：HLS
    - 2：DASH
    - 3：HLS+DASH
    - 4：MP4
    - 5：MP3
    - 6：ADTS
    
    > pack_type设置为5和6时，不能设置视频参数。
  --video_common.GOP_structure
    optional    boolean    body    GOP类型（暂不开放）
    0: Closed (Default)
    1:Open
  --video_common.aspect_ratio
    optional    integer    body    纵横比，图像缩放方式
  --video_common.bframes_count
    optional    integer    body    最大B帧间隔。
    
    取值范围：
    - H264：[0，7]，默认值为4。
    - H265：[0，7]，默认值为7。
    
    单位：帧。
  --video_common.black_cut
    optional    integer    body    黑边剪裁类型
    
    取值如下：
    - 0：不开启黑边剪裁
    - 1：开启黑边剪裁，低复杂度算法，针对长视频（>5分钟）
    - 2：开启黑边剪裁，高复杂度算法，针对短视频（<=5分钟）
  --video_common.codec
    optional    integer    body    视频编码格式。
    
    取值如下：
    - 1：表示H.264。
    - 2：表示H.265。
  --video_common.frame_rate
    optional    integer    body    帧率
    
    取值范围：0或[5,60]之间的整数，0表示自适应
    
    单位：帧每秒
  --video_common.level
    optional    integer    body    编码级别。
    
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
  --video_common.max_iframes_interval
    optional    integer    body    I帧最大间隔
    
    取值范围：[2，10]。
    
    默认值：5。
    
    单位：秒。
  --video_common.output_policy
    optional    string    body    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  --video_common.preset
    optional    integer    body    编码质量等级。
    
    取值如下：
    - 1：VIDEO_PRESET_SPEED，编码快速档位
    - 3：VIDEO_PRESET_HIGHQUALITY，编码高质量档位
    - 4：VIDEO_PRESET_QUALITY，编码质量档位
    - 5：VIDEO_PRESET_BALANCE，编码平衡档位
    默认值1。
  --video_common.profile
    optional    integer    body    编码档次，建议设为3。
    
    取值如下：
    - 1：VIDEO_PROFILE_H264_BASE
    - 2：VIDEO_PROFILE_H264_MAIN
    - 3：VIDEO_PROFILE_H264_HIGH
    - 4：VIDEO_PROFILE_H265_MAIN
  --video_common.ref_frames_count
    optional    integer    body    最大参考帧数。
    
    取值范围：
    - H264：[1，8]，默认值为4 。
    -	H265：固定值4。
    
    单位：帧。
  --video_common.sr_factor
    optional    string    body    超分倍数
    
    取值如下：
    - 2：两倍超分
  --video_common.sync_timestamp
    optional    boolean    body    降帧率时是否同步调整时间戳 在配置降帧率场景下有效。
    取值如下：
    - false：不调整时间戳；
    - true：根据 frame_rate 配置的帧率，重新计算时间戳。
  --videos.[N].bitrate
    optional    integer    body    输出平均码率。
    
    取值范围：0或[40,30000]之间的整数。
    
    单位：kbit/s
    
    若设置为0，则输出平均码率为自适应值。
  --videos.[N].height
    optional    integer    body    视频高度（单位：像素）
    - H264：范围[32,2880]，必须为2的倍数
    - H265：范围[240,2880]，必须是4的倍数
  --videos.[N].stream_name
    optional    string    body    流名称
  --videos.[N].width
    optional    integer    body    视频宽度（单位：像素）
    - H264：范围[32,4096]，必须为2的倍数
    - H265：范围[320,4096]，必须是4的倍数
```

## 请求示例

1. 执行 `hcloud MPC CreateTemplateGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateTemplateGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "audio": {
      "bitrate": 1,
      "channels": 1,
      "codec": 1,
      "output_policy": "value",
      "sample_rate": 1
    },
    "common": {
      "PVC": true,
      "PVC_strength": "value",
      "PVC_version": "value",
      "QDS": true,
      "dash_interval": 1,
      "hls_interval": 1,
      "pack_type": 1
    },
    "name": "value",
    "video_common": {
      "GOP_structure": true,
      "aspect_ratio": 1,
      "bframes_count": 1,
      "black_cut": 1,
      "codec": 1,
      "frame_rate": 1,
      "level": 1,
      "max_iframes_interval": 1,
      "output_policy": "value",
      "preset": 1,
      "profile": 1,
      "ref_frames_count": 1,
      "sr_factor": "value",
      "sync_timestamp": true
    },
    "videos": [
      {
        "bitrate": 1,
        "height": 1,
        "stream_name": "value",
        "width": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateTemplateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  template_group.group_id
    string    模板组id
  template_group.name
    string    模板组名称
  template_group.template_ids.[N]
    array<integer>    模板组模板ID
  template_group.videos.[N].template_id
    integer    模板ID
  template_group.videos.[N].width
    integer    视频宽度（单位：像素）
    - H264：范围[32,4096]，必须为2的倍数
    - H265：范围[320,4096]，必须是4的倍数
  template_group.videos.[N].height
    integer    视频高度（单位：像素）
    - H264：范围[32,2880]，必须为2的倍数
    - H265：范围[240,2880]，必须是4的倍数
  template_group.videos.[N].bitrate
    integer    输出平均码率。
    
    取值范围：0或[40,30000]之间的整数。
    
    单位：kbit/s
    
    若设置为0，则输出平均码率为自适应值。
  template_group.videos.[N].stream_name
    string    流名称
  template_group.audio.output_policy
    string    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  template_group.audio.codec
    integer    音频编码格式。
    
    取值如下：
    
    - 1：AAC格式。
    - 2：HEAAC1格式 。
    - 3：HEAAC2格式。
    - 4：MP3格式 。
  template_group.audio.sample_rate
    integer    音频采样率。
    
    取值如下：
    
    - 1：AUDIO_SAMPLE_AUTO
    - 2：AUDIO_SAMPLE_22050（22050Hz）
    - 3：AUDIO_SAMPLE_32000（32000Hz）
    - 4：AUDIO_SAMPLE_44100（44100Hz）
    - 5：AUDIO_SAMPLE_48000（48000Hz）
    - 6：AUDIO_SAMPLE_96000（96000Hz）
  template_group.audio.bitrate
    integer    音频码率。
    
    取值范围：0或[8,1000]。
    
    单位：kbit/s。
  template_group.audio.channels
    integer    声道数。
    
    取值如下：
    - 1：AUDIO_CHANNELS_1
    - 2：AUDIO_CHANNELS_2
    - 6：AUDIO_CHANNELS_5_1
  template_group.video_common.output_policy
    string    输出策略。
    
    取值如下：
    - discard
    - transcode
    
    >- 当视频参数中的“output_policy”为"discard"，且音频参数中的“output_policy”为“transcode”时，表示只输出音频。
    >- 当视频参数中的“output_policy”为"transcode"，且音频参数中的“output_policy”为“discard”时，表示只输出视频。
    >- 同时为"discard"时不合法。
    >- 同时为“transcode”时，表示输出音视频。
  template_group.video_common.codec
    integer    视频编码格式。
    
    取值如下：
    - 1：表示H.264。
    - 2：表示H.265。
  template_group.video_common.profile
    integer    编码档次，建议设为3。
    
    取值如下：
    - 1：VIDEO_PROFILE_H264_BASE
    - 2：VIDEO_PROFILE_H264_MAIN
    - 3：VIDEO_PROFILE_H264_HIGH
    - 4：VIDEO_PROFILE_H265_MAIN
  template_group.video_common.level
    integer    编码级别。
    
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
  template_group.video_common.preset
    integer    编码质量等级。
    
    取值如下：
    - 1：VIDEO_PRESET_SPEED，编码快速档位
    - 3：VIDEO_PRESET_HIGHQUALITY，编码高质量档位
    - 4：VIDEO_PRESET_QUALITY，编码质量档位
    - 5：VIDEO_PRESET_BALANCE，编码平衡档位
    默认值1。
  template_group.video_common.ref_frames_count
    integer    最大参考帧数。
    
    取值范围：
    - H264：[1，8]，默认值为4 。
    -	H265：固定值4。
    
    单位：帧。
  template_group.video_common.max_iframes_interval
    integer    I帧最大间隔
    
    取值范围：[2，10]。
    
    默认值：5。
    
    单位：秒。
  template_group.video_common.bframes_count
    integer    最大B帧间隔。
    
    取值范围：
    - H264：[0，7]，默认值为4。
    - H265：[0，7]，默认值为7。
    
    单位：帧。
  template_group.video_common.frame_rate
    integer    帧率
    
    取值范围：0或[5,60]之间的整数，0表示自适应
    
    单位：帧每秒
  template_group.video_common.sync_timestamp
    boolean    降帧率时是否同步调整时间戳 在配置降帧率场景下有效。
    取值如下：
    - false：不调整时间戳；
    - true：根据 frame_rate 配置的帧率，重新计算时间戳。
  template_group.video_common.aspect_ratio
    integer    纵横比，图像缩放方式
  template_group.video_common.black_cut
    integer    黑边剪裁类型
    
    取值如下：
    - 0：不开启黑边剪裁
    - 1：开启黑边剪裁，低复杂度算法，针对长视频（>5分钟）
    - 2：开启黑边剪裁，高复杂度算法，针对短视频（<=5分钟）
  template_group.video_common.GOP_structure
    boolean    GOP类型（暂不开放）
    0: Closed (Default)
    1:Open
  template_group.video_common.sr_factor
    string    超分倍数
    
    取值如下：
    - 2：两倍超分
  template_group.common.QDS
    boolean    QDS开关
    0：关闭（当前默认关闭）
    1：开启
  template_group.common.PVC
    boolean    是否开启高清低码功能。
    
    取值如下：
    - false：关闭。
    - true：开启。
  template_group.common.PVC_version
    string    PVC版本（PVC开启时，此字段才生效）
    “2.0_normal”：感知编码2.0（降码率30%~40%）
    “2.0_high”：感知编码2.0+画质增强
  template_group.common.PVC_strength
    string    PVC感知编码强度（PVC开启时，此字段才生效），默认取值 “100”
    “100”：主观质量不变
    “70”：主观质量适当下降
  template_group.common.hls_interval
    integer    HLS分片间隔，仅封装类型“pack_type”取值为1或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  template_group.common.dash_interval
    integer    DASH间隔，仅封装类型“pack_type”取值为2或3时，该参数生效。
    
    取值范围：[2，10]。
    
    单位：秒。
  template_group.common.pack_type
    integer    封装类型。
    
    取值如下：
    - 1：HLS
    - 2：DASH
    - 3：HLS+DASH
    - 4：MP4
    - 5：MP3
    - 6：ADTS
    
    > pack_type设置为5和6时，不能设置视频参数。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "template_group": {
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
    "group_id": "f7fc420b17db414fb11652671581bb6d",
    "name": "my_templateGroup",
    "template_ids": [
      286548
    ],
    "video_common": {
      "GOP_structure": false,
      "bframes_count": 4,
      "codec": 1,
      "frame_rate": 0,
      "level": 15,
      "max_iframes_interval": 5,
      "output_policy": "transcode",
      "preset": 1,
      "profile": 3,
      "sr_factor": null,
      "sync_timestamp": false
    },
    "videos": [
      {
        "bitrate": 200,
        "height": 270,
        "template_id": 286548,
        "width": 480
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
