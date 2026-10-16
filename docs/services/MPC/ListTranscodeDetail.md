# ListTranscodeDetail

查询媒资转码详情

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/transcodings/detail`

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
  --x-vod-projectId
    optional    string    header    VOD调用MPC携带的客户projectId
  --task_id
    optional    array<string>    query    转码服务接受任务后产生的任务ID。一次最多10个
```

## 请求示例

1. 执行 `hcloud MPC ListTranscodeDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListTranscodeDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "task_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud MPC ListTranscodeDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_array.[N].task_id
    string    任务ID。
  task_array.[N].status
    string    任务执行状态，取值如下。
  task_array.[N].progress
    integer    任务执行进度百分比, 取值范围：[0, 100]。
  task_array.[N].create_time
    string    转码任务启动时间
  task_array.[N].start_time
    string    下发xcode任务成功时间
  task_array.[N].end_time
    string    转码任务结束时间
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
  task_array.[N].user_data
    string    用户数据。
  task_array.[N].audit_report.black_position
    string    疑似黑边位置信息，参数格式：top:bottom:left:right
  task_array.[N].output_url
    string    质检文件输出路径
  task_array.[N].error_code
    string    转码任务错误码。
  task_array.[N].description
    string    转码任务描述，当转码出现异常时，此字段为异常的原因。
  task_array.[N].media_detail.features.[N]
    array<string>    任务名称
  task_array.[N].media_detail.origin_para.duration
    integer    片源时长，单位：秒
  task_array.[N].media_detail.origin_para.duration_ms
    integer    片源时长，单位：毫秒
  task_array.[N].media_detail.origin_para.file_format
    string    文件格式
  task_array.[N].media_detail.origin_para.video.width
    integer    视频宽度
  task_array.[N].media_detail.origin_para.video.height
    integer    视频高度
  task_array.[N].media_detail.origin_para.video.bitrate
    integer    视频码率，单位: kbit/s
  task_array.[N].media_detail.origin_para.video.bitrate_bps
    integer    视频码率，单位: bit/s
  task_array.[N].media_detail.origin_para.video.frame_rate
    integer    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  task_array.[N].media_detail.origin_para.video.codec
    string    视频编码格式
  task_array.[N].media_detail.origin_para.video.dynamic_range
    string    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  task_array.[N].media_detail.origin_para.video.peak_bitrate
    integer    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  task_array.[N].media_detail.origin_para.video.duration
    string    视频流时长，单位：秒
  task_array.[N].media_detail.origin_para.video.duration_ms
    string    视频流时长，单位：毫秒
  task_array.[N].media_detail.origin_para.video.rotate
    number    视频拍摄时的选择角度，单位：度。
  task_array.[N].media_detail.origin_para.audio.language
    string    声轨语言。
  task_array.[N].media_detail.origin_para.audio.codec
    string    音频编码格式
  task_array.[N].media_detail.origin_para.audio.sample
    integer    音频采样率
  task_array.[N].media_detail.origin_para.audio.channels
    integer    音频信道
  task_array.[N].media_detail.origin_para.audio.sky_switch
    integer    是否开启了天空音。
  task_array.[N].media_detail.origin_para.audio.bitrate
    integer    音频码率，单位: kbit/s
  task_array.[N].media_detail.origin_para.audio.bitrate_bps
    integer    音频码率，单位: bit/s
  task_array.[N].media_detail.origin_para.audio.volume_adjust
    string    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  task_array.[N].media_detail.origin_para.audio.volume
    string    输出的音频平均音量
  task_array.[N].media_detail.origin_para.audio.file_size
    integer    媒体流文件大小，单位kb
  task_array.[N].media_detail.origin_para.audio.duration
    string    音频流时长，单位：秒
  task_array.[N].media_detail.origin_para.audio.duration_ms
    string    音频流时长，单位：毫秒
  task_array.[N].media_detail.origin_para.audio.embed_video
    integer    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
  task_array.[N].media_detail.output_video_paras.[N].template_id
    integer    输出视频对应的模板ID
  task_array.[N].media_detail.output_video_paras.[N].size
    integer    视频大小
  task_array.[N].media_detail.output_video_paras.[N].pack
    string    视频封装格式
  task_array.[N].media_detail.output_video_paras.[N].video.width
    integer    视频宽度
  task_array.[N].media_detail.output_video_paras.[N].video.height
    integer    视频高度
  task_array.[N].media_detail.output_video_paras.[N].video.bitrate
    integer    视频码率，单位: kbit/s
  task_array.[N].media_detail.output_video_paras.[N].video.bitrate_bps
    integer    视频码率，单位: bit/s
  task_array.[N].media_detail.output_video_paras.[N].video.frame_rate
    integer    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  task_array.[N].media_detail.output_video_paras.[N].video.codec
    string    视频编码格式
  task_array.[N].media_detail.output_video_paras.[N].video.dynamic_range
    string    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  task_array.[N].media_detail.output_video_paras.[N].video.peak_bitrate
    integer    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  task_array.[N].media_detail.output_video_paras.[N].video.duration
    string    视频流时长，单位：秒
  task_array.[N].media_detail.output_video_paras.[N].video.duration_ms
    string    视频流时长，单位：毫秒
  task_array.[N].media_detail.output_video_paras.[N].video.rotate
    number    视频拍摄时的选择角度，单位：度。
  task_array.[N].media_detail.output_video_paras.[N].audio.language
    string    声轨语言。
  task_array.[N].media_detail.output_video_paras.[N].audio.codec
    string    音频编码格式
  task_array.[N].media_detail.output_video_paras.[N].audio.sample
    integer    音频采样率
  task_array.[N].media_detail.output_video_paras.[N].audio.channels
    integer    音频信道
  task_array.[N].media_detail.output_video_paras.[N].audio.sky_switch
    integer    是否开启了天空音。
  task_array.[N].media_detail.output_video_paras.[N].audio.bitrate
    integer    音频码率，单位: kbit/s
  task_array.[N].media_detail.output_video_paras.[N].audio.bitrate_bps
    integer    音频码率，单位: bit/s
  task_array.[N].media_detail.output_video_paras.[N].audio.volume_adjust
    string    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  task_array.[N].media_detail.output_video_paras.[N].audio.volume
    string    输出的音频平均音量
  task_array.[N].media_detail.output_video_paras.[N].audio.file_size
    integer    媒体流文件大小，单位kb
  task_array.[N].media_detail.output_video_paras.[N].audio.duration
    string    音频流时长，单位：秒
  task_array.[N].media_detail.output_video_paras.[N].audio.duration_ms
    string    音频流时长，单位：毫秒
  task_array.[N].media_detail.output_video_paras.[N].audio.embed_video
    integer    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
  task_array.[N].media_detail.output_video_paras.[N].file_name
    string    输出片源文件名
  task_array.[N].media_detail.output_video_paras.[N].manifest_name
    string    独立mpd索引文件名
  task_array.[N].media_detail.output_video_paras.[N].conver_duration
    number    折算后视频时长
  task_array.[N].media_detail.output_video_paras.[N].error.code
    string    错误码
  task_array.[N].media_detail.output_video_paras.[N].error.msg
    string    错误信息
  task_array.[N].media_detail.replace_sub_index.[N]
    array<string>    被替换的子索引文件
  task_array.[N].media_detail.output_thumbnail_para.total_pictures
    integer    抽帧图片张数
  task_array.[N].media_detail.output_thumbnail_para.width
    integer    抽帧图片宽度
  task_array.[N].media_detail.output_thumbnail_para.height
    integer    抽帧图片高度
  task_array.[N].media_detail.output_thumbnail_para.file_name
    string    抽帧文件名
  task_array.[N].media_detail.output_thumbnail_para.output.bucket
    string    OBS的bucket名称。
  task_array.[N].media_detail.output_thumbnail_para.output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  task_array.[N].media_detail.output_thumbnail_para.output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  task_array.[N].media_detail.output_thumbnail_para.output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  task_array.[N].media_detail.output_watermark_paras.time_duration
    integer    水印时长
  task_array.[N].media_detail.metadata.[N].name
    string    metadata名称
  task_array.[N].media_detail.metadata.[N].value
    string    metadata值
  task_array.[N].xcode_error.error_code
    string    错误码。
  task_array.[N].xcode_error.error_msg
    string    错误描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_array": [
    {
      "audit_report": {
        "black_position": "string"
      },
      "create_time": "string",
      "description": "string",
      "end_time": "string",
      "error_code": "string",
      "input": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "media_detail": {
        "features": [
          "string"
        ],
        "metadata": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "origin_para": {
          "audio": {
            "bitrate": 0,
            "bitrate_bps": 0,
            "channels": 0,
            "codec": "string",
            "duration": "string",
            "duration_ms": "string",
            "embed_video": 0,
            "file_size": 0,
            "language": "string",
            "sample": 0,
            "sky_switch": 0,
            "volume": "string",
            "volume_adjust": "up"
          },
          "duration": 0,
          "duration_ms": 0,
          "file_format": "string",
          "video": {
            "bitrate": 0,
            "bitrate_bps": 0,
            "codec": "string",
            "duration": "string",
            "duration_ms": "string",
            "dynamic_range": "SDR",
            "frame_rate": 0,
            "height": 0,
            "peak_bitrate": 0,
            "rotate": 0,
            "width": 0
          }
        },
        "output_thumbnail_para": {
          "file_name": "string",
          "height": 0,
          "output": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "total_pictures": 0,
          "width": 0
        },
        "output_video_paras": [
          {
            "audio": {
              "bitrate": 0,
              "bitrate_bps": 0,
              "channels": 0,
              "codec": "string",
              "duration": "string",
              "duration_ms": "string",
              "embed_video": 0,
              "file_size": 0,
              "language": "string",
              "sample": 0,
              "sky_switch": 0,
              "volume": "string",
              "volume_adjust": "up"
            },
            "conver_duration": 0,
            "error": {
              "code": "string",
              "msg": "string"
            },
            "file_name": "string",
            "manifest_name": "string",
            "pack": "string",
            "size": 0,
            "template_id": 0,
            "video": {
              "bitrate": 0,
              "bitrate_bps": 0,
              "codec": "string",
              "duration": "string",
              "duration_ms": "string",
              "dynamic_range": "SDR",
              "frame_rate": 0,
              "height": 0,
              "peak_bitrate": 0,
              "rotate": 0,
              "width": 0
            }
          }
        ],
        "output_watermark_paras": {
          "time_duration": 0
        },
        "replace_sub_index": [
          "string"
        ]
      },
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "output_url": "string",
      "progress": 0,
      "start_time": "string",
      "status": "NO_TASK",
      "task_id": "string",
      "user_data": "string",
      "xcode_error": {
        "error_code": "string",
        "error_msg": "string"
      }
    }
  ]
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
