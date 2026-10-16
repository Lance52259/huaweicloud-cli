# CreateCtmCallBack

## 典型场景 ##
  ctm通知mpc。
## 接口功能 ##
  ctm调用此接口通知mpc转码结果。
## 接口约束 ##
  无。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/ctm/notification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --status
    required    string    body    任务执行状态。
  --task_id
    required    integer    body    任务ID
  --type
    required    string    body    任务类型。
  --bill.features.[N]
    optional    array<string>    body    任务名称
  --bill.origin_para.audio.bitrate
    optional    integer    body    音频码率，单位: kbit/s
  --bill.origin_para.audio.bitrate_bps
    optional    integer    body    音频码率，单位: bit/s
  --bill.origin_para.audio.channels
    optional    integer    body    音频信道
  --bill.origin_para.audio.codec
    optional    string    body    音频编码格式
  --bill.origin_para.audio.duration
    optional    string    body    音频流时长，单位：秒
  --bill.origin_para.audio.duration_ms
    optional    string    body    音频流时长，单位：毫秒
  --bill.origin_para.audio.embed_video
    optional    integer    body    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
  --bill.origin_para.audio.file_size
    optional    integer    body    媒体流文件大小，单位kb
  --bill.origin_para.audio.language
    optional    string    body    声轨语言。
  --bill.origin_para.audio.sample
    optional    integer    body    音频采样率
  --bill.origin_para.audio.sky_switch
    optional    integer    body    是否开启了天空音。
  --bill.origin_para.audio.volume
    optional    string    body    输出的音频平均音量
  --bill.origin_para.audio.volume_adjust
    optional    string    body    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  --bill.origin_para.duration
    optional    integer    body    片源时长
  --bill.origin_para.duration_ms
    optional    integer    body    片源时长，单位：毫秒
  --bill.origin_para.file_format
    optional    string    body    文件格式
  --bill.origin_para.size
    optional    integer    body    片源大小
  --bill.origin_para.video.bitrate
    optional    integer    body    视频码率，单位: kbit/s
  --bill.origin_para.video.bitrate_bps
    optional    integer    body    视频码率，单位: bit/s
  --bill.origin_para.video.codec
    optional    string    body    视频编码格式
  --bill.origin_para.video.duration
    optional    string    body    视频流时长，单位：秒
  --bill.origin_para.video.duration_ms
    optional    string    body    视频流时长，单位：毫秒
  --bill.origin_para.video.dynamic_range
    optional    string    body    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  --bill.origin_para.video.frame_rate
    optional    integer    body    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --bill.origin_para.video.height
    optional    integer    body    视频高度
  --bill.origin_para.video.peak_bitrate
    optional    integer    body    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  --bill.origin_para.video.rotate
    optional    number    body    视频拍摄时的选择角度，单位：度。
  --bill.origin_para.video.width
    optional    integer    body    视频宽度
  --bill.output_convert_para.[N].duration
    optional    integer    body    离线转换输出时长大小。
  --bill.output_convert_para.[N].file_size
    optional    integer    body    离线转换输出片源大小。
  --bill.output_crop_para.position
    optional    string    body    黑边位置
  --bill.output_crop_para.suspected_black_border
    optional    string    body    疑似黑边
  --bill.output_thumbnail_para.file_name
    optional    string    body    抽帧文件名
  --bill.output_thumbnail_para.height
    optional    integer    body    抽帧图片高度
  --bill.output_thumbnail_para.total_pictures
    optional    integer    body    抽帧图片张数
  --bill.output_thumbnail_para.width
    optional    integer    body    抽帧图片宽度
  --bill.output_video_paras.[N].audio.bitrate
    optional    integer    body    音频码率，单位: kbit/s
  --bill.output_video_paras.[N].audio.bitrate_bps
    optional    integer    body    音频码率，单位: bit/s
  --bill.output_video_paras.[N].audio.channels
    optional    integer    body    音频信道
  --bill.output_video_paras.[N].audio.codec
    optional    string    body    音频编码格式
  --bill.output_video_paras.[N].audio.duration
    optional    string    body    音频流时长，单位：秒
  --bill.output_video_paras.[N].audio.duration_ms
    optional    string    body    音频流时长，单位：毫秒
  --bill.output_video_paras.[N].audio.embed_video
    optional    integer    body    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
  --bill.output_video_paras.[N].audio.file_size
    optional    integer    body    媒体流文件大小，单位kb
  --bill.output_video_paras.[N].audio.language
    optional    string    body    声轨语言。
  --bill.output_video_paras.[N].audio.sample
    optional    integer    body    音频采样率
  --bill.output_video_paras.[N].audio.sky_switch
    optional    integer    body    是否开启了天空音。
  --bill.output_video_paras.[N].audio.volume
    optional    string    body    输出的音频平均音量
  --bill.output_video_paras.[N].audio.volume_adjust
    optional    string    body    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  --bill.output_video_paras.[N].conver_duration
    optional    number    body    折算后视频时长。
  --bill.output_video_paras.[N].error.code
    optional    string    body    错误码
  --bill.output_video_paras.[N].error.msg
    optional    string    body    错误消息
  --bill.output_video_paras.[N].file_name
    optional    string    body    输出片源文件名
  --bill.output_video_paras.[N].manifest_name
    optional    string    body    独立mpd索引文件名
  --bill.output_video_paras.[N].pack
    optional    string    body    视频封装格式
  --bill.output_video_paras.[N].size
    optional    integer    body    视频大小
  --bill.output_video_paras.[N].template_id
    optional    integer    body    输出视频对应的模板ID
  --bill.output_video_paras.[N].video.bitrate
    optional    integer    body    视频码率，单位: kbit/s
  --bill.output_video_paras.[N].video.bitrate_bps
    optional    integer    body    视频码率，单位: bit/s
  --bill.output_video_paras.[N].video.codec
    optional    string    body    视频编码格式
  --bill.output_video_paras.[N].video.duration
    optional    string    body    视频流时长，单位：秒
  --bill.output_video_paras.[N].video.duration_ms
    optional    string    body    视频流时长，单位：毫秒
  --bill.output_video_paras.[N].video.dynamic_range
    optional    string    body    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  --bill.output_video_paras.[N].video.frame_rate
    optional    integer    body    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --bill.output_video_paras.[N].video.height
    optional    integer    body    视频高度
  --bill.output_video_paras.[N].video.peak_bitrate
    optional    integer    body    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  --bill.output_video_paras.[N].video.rotate
    optional    number    body    视频拍摄时的选择角度，单位：度。
  --bill.output_video_paras.[N].video.width
    optional    integer    body    视频宽度
  --bill.output_watermark_paras.[N].time_duration
    optional    integer    body    水印时长
  --bill.replace_sub_index.[N]
    optional    array<string>    body    被替换的子索引文件
  --bill.second_process.cuva.input_url
    optional    string    body    cuva二次转码后的输入路径
  --bill.second_process.video_enhance.input_url
    optional    string    body    视频增加二次转码后的输入路径
  --error.code
    optional    string    body    错误码
  --error.msg
    optional    string    body    错误消息
  --output_url
    optional    string    body    输出路径
  --time_spend.doing
    optional    integer    body    转码时长
  --time_spend.waiting
    optional    integer    body    转码排队时长
  --tips.[N].code
    optional    string    body    错误码
  --tips.[N].msg
    optional    string    body    错误消息
```

## 请求示例

1. 执行 `hcloud MPC CreateCtmCallBack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateCtmCallBack --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bill": {
      "features": [
        {}
      ],
      "origin_para": {
        "audio": {
          "bitrate": 1,
          "bitrate_bps": 1,
          "channels": 1,
          "codec": "value",
          "duration": "value",
          "duration_ms": "value",
          "embed_video": 1,
          "file_size": 1,
          "language": "value",
          "sample": 1,
          "sky_switch": 1,
          "volume": "value",
          "volume_adjust": "value"
        },
        "duration": 1,
        "duration_ms": 1,
        "file_format": "value",
        "size": 1,
        "video": {
          "bitrate": 1,
          "bitrate_bps": 1,
          "codec": "value",
          "duration": "value",
          "duration_ms": "value",
          "dynamic_range": "value",
          "frame_rate": 1,
          "height": 1,
          "peak_bitrate": 1,
          "rotate": 1,
          "width": 1
        }
      },
      "output_convert_para": [
        {
          "duration": 1,
          "file_size": 1
        }
      ],
      "output_crop_para": {
        "position": "value",
        "suspected_black_border": "value"
      },
      "output_thumbnail_para": {
        "file_name": "value",
        "height": 1,
        "total_pictures": 1,
        "width": 1
      },
      "output_video_paras": [
        {
          "audio": {
            "bitrate": 1,
            "bitrate_bps": 1,
            "channels": 1,
            "codec": "value",
            "duration": "value",
            "duration_ms": "value",
            "embed_video": 1,
            "file_size": 1,
            "language": "value",
            "sample": 1,
            "sky_switch": 1,
            "volume": "value",
            "volume_adjust": "value"
          },
          "conver_duration": 1,
          "error": {
            "code": "value",
            "msg": "value"
          },
          "file_name": "value",
          "manifest_name": "value",
          "pack": "value",
          "size": 1,
          "template_id": 1,
          "video": {
            "bitrate": 1,
            "bitrate_bps": 1,
            "codec": "value",
            "duration": "value",
            "duration_ms": "value",
            "dynamic_range": "value",
            "frame_rate": 1,
            "height": 1,
            "peak_bitrate": 1,
            "rotate": 1,
            "width": 1
          }
        }
      ],
      "output_watermark_paras": [
        {
          "time_duration": 1
        }
      ],
      "replace_sub_index": [
        {}
      ],
      "second_process": {
        "cuva": {
          "input_url": "value"
        },
        "video_enhance": {
          "input_url": "value"
        }
      }
    },
    "error": {
      "code": "value",
      "msg": "value"
    },
    "output_url": "value",
    "status": "value",
    "task_id": 1,
    "time_spend": {
      "doing": 1,
      "waiting": 1
    },
    "tips": [
      {
        "code": "value",
        "msg": "value"
      }
    ],
    "type": "value"
  }
}
```

```bash
hcloud MPC CreateCtmCallBack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
