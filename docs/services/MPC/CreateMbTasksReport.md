# CreateMbTasksReport

## 典型场景 ##
  合并音频多声道文件任务、重置音频文件声轨任务上报结果接口。
## 接口功能 ##
  合并音频多声道文件任务、重置音频文件声轨任务上报结果接口。
## 接口约束 ##
  无。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`PUT /v1/mediabox/tasks/report`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --parameter.metadata.audio.[N].bitrate
    optional    integer    body    音频码率，单位: kbit/s
  --parameter.metadata.audio.[N].bitrate_bps
    optional    integer    body    音频码率，单位: bit/s
  --parameter.metadata.audio.[N].channels
    optional    integer    body    音频信道
  --parameter.metadata.audio.[N].codec
    optional    string    body    音频编码格式
  --parameter.metadata.audio.[N].duration
    optional    string    body    音频流时长，单位：秒
  --parameter.metadata.audio.[N].duration_ms
    optional    string    body    音频流时长，单位：毫秒
  --parameter.metadata.audio.[N].embed_video
    optional    integer    body    音频是否合入到视频文件中，
    取值如下：
    
    - 0：否。
    - 1：是，
    
    单位kbps
  --parameter.metadata.audio.[N].file_size
    optional    integer    body    媒体流文件大小，单位kb
  --parameter.metadata.audio.[N].language
    optional    string    body    声轨语言。
  --parameter.metadata.audio.[N].sample
    optional    integer    body    音频采样率
  --parameter.metadata.audio.[N].sky_switch
    optional    integer    body    是否开启了天空音。
  --parameter.metadata.audio.[N].volume
    optional    string    body    输出的音频平均音量
  --parameter.metadata.audio.[N].volume_adjust
    optional    string    body    表示音量的调节方式
    
    取值如下：
    - up
    - original
    - down
  --parameter.metadata.bitrate
    optional    integer    body    总码率。单位：bit/秒
  --parameter.metadata.duration
    optional    integer    body    视频时长。单位：秒。
  --parameter.metadata.duration_ms
    optional    number    body    视频时长，带小数位显示。单位：秒。
  --parameter.metadata.format
    optional    string    body    文件封装格式。
  --parameter.metadata.md5
    optional    string    body    视频的 md5 值。
  --parameter.metadata.size
    optional    integer    body    文件大小。
  --parameter.metadata.video.[N].bitrate
    optional    integer    body    视频码率，单位: kbit/s
  --parameter.metadata.video.[N].bitrate_bps
    optional    integer    body    视频码率，单位: bit/s
  --parameter.metadata.video.[N].codec
    optional    string    body    视频编码格式
  --parameter.metadata.video.[N].duration
    optional    string    body    视频流时长，单位：秒
  --parameter.metadata.video.[N].duration_ms
    optional    string    body    视频流时长，单位：毫秒
  --parameter.metadata.video.[N].dynamic_range
    optional    string    body    片源动态范围类型。
    
    取值如下：
    - SDR
    - HDR10
    - CUVA_HDR
  --parameter.metadata.video.[N].frame_rate
    optional    integer    body    帧率。
    
      取值范围：0或[5,60]，0表示自适应。
    
      单位：帧每秒。
    
      > 若设置的帧率不在取值范围内，则自动调整为0，若设置的帧率高于片源帧率，则自动调整为片源帧率。
  --parameter.metadata.video.[N].height
    optional    integer    body    视频高度
  --parameter.metadata.video.[N].peak_bitrate
    optional    integer    body    视频峰值码率，值与索引文件内的视频峰值码率保持一致。
  --parameter.metadata.video.[N].rotate
    optional    number    body    视频拍摄时的选择角度，单位：度。
  --parameter.metadata.video.[N].width
    optional    integer    body    视频宽度
  --parameter.output_filename
    optional    string    body    输出文件名称。
  --parameter.status_description
    optional    string    body    具体状态描述，FAILED时可用于分析问题。
  --retry
    optional    boolean    body    失败任务是否重试。
  --status
    optional    string    body    任务执行状态。
    取值为RUNNING/FINISHED/FAILED。
  --task_id
    optional    string    body    任务ID。
    如果返回值为200 OK，为接受任务后产生的任务ID。
  --task_name
    optional    string    body    任务名称。
    取值为RESET_TRACKS/MERGE_CHANNELS。
```

## 请求示例

1. 执行 `hcloud MPC CreateMbTasksReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateMbTasksReport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "parameter": {
      "metadata": {
        "audio": [
          {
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
          }
        ],
        "bitrate": 1,
        "duration": 1,
        "duration_ms": 1,
        "format": "value",
        "md5": "value",
        "size": 1,
        "video": [
          {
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
        ]
      },
      "output_filename": "value",
      "status_description": "value"
    },
    "retry": true,
    "status": "value",
    "task_id": "value",
    "task_name": "value"
  }
}
```

```bash
hcloud MPC CreateMbTasksReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
