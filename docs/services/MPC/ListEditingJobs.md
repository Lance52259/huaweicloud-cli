# ListEditingJobs

查询剪辑任务的状态。

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/editing/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    array<string>    query    任务ID。一次最多10个
```

## 请求示例

1. 执行 `hcloud MPC ListEditingJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListEditingJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "job_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud MPC ListEditingJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_array.[N].job_id
    string    任务ID
  job_array.[N].status
    string    任务执行状态，取值如下。WAITING：等待启动 PROCESSING：处理中
    SUCCEEDED：处理成功。FAILED：处理失败。
  job_array.[N].error_code
    string    任务的返回码。
  job_array.[N].exec_description
    string    处理信息。
  job_array.[N].description
    string    处理信息。
  job_array.[N].progress
    integer    任务执行进度百分比, 取值范围：[0, 100]。
  job_array.[N].create_time
    string    剪切拼接任务创建时间 格式 yyyyMMddHHmmss 必须是与时区无关的UTC时间
  job_array.[N].start_time
    string    剪切拼接任务开始时间 格式 yyyyMMddHHmmss 必须是与时区无关的UTC时间
  job_array.[N].end_time
    string    剪切拼接任务结束时间 格式 yyyyMMddHHmmss 必须是与时区无关的UTC时间
  job_array.[N].metadata.[N].name
    string    metadata名称
  job_array.[N].metadata.[N].value
    string    metadata值
  job_array.[N].user_data
    string    用户自定义数据
  job_array.[N].output.bucket
    string    OBS的bucket名称。
  job_array.[N].output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  job_array.[N].output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  job_array.[N].output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  job_array.[N].editing_output.duration
    integer    输出片源时长 单位秒
  job_array.[N].editing_output.format
    string    输出封装格式
  job_array.[N].editing_output.size
    integer    媒体文件大小，单位：KByte。
  job_array.[N].editing_output.size_byte
    integer    媒体文件大小，单位：Byte。
  job_array.[N].editing_output.video_info.width
    integer    视频宽度
  job_array.[N].editing_output.video_info.height
    integer    视频高度
  job_array.[N].editing_output.video_info.bitrate
    integer    视频码率，单位: kbit/s
  job_array.[N].editing_output.video_info.bitrate_bps
    integer    视频码率，单位: bit/s
  job_array.[N].editing_output.video_info.frame_rate
    integer    输出帧率。
  job_array.[N].editing_output.video_info.codec
    string    视频编码格式
  job_array.[N].editing_output.audio_info.[N].codec
    string    音频编码格式
  job_array.[N].editing_output.audio_info.[N].sample
    integer    音频采样率
  job_array.[N].editing_output.audio_info.[N].channels
    integer    音频信道
  job_array.[N].editing_output.audio_info.[N].bitrate
    integer    音频码率，单位: kbit/s
  job_array.[N].editing_output.audio_info.[N].bitrate_bps
    integer    音频码率，单位: bit/s
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_array": [
    {
      "create_time": "string",
      "description": "string",
      "editing_output": {
        "audio_info": [
          {
            "bitrate": 0,
            "bitrate_bps": 0,
            "channels": 0,
            "codec": "string",
            "sample": 0
          }
        ],
        "duration": 0,
        "format": "string",
        "size": 0,
        "size_byte": 0,
        "video_info": {
          "bitrate": 0,
          "bitrate_bps": 0,
          "codec": "string",
          "frame_rate": 0,
          "height": 0,
          "width": 0
        }
      },
      "end_time": "string",
      "error_code": "string",
      "exec_description": "string",
      "job_id": "string",
      "metadata": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "progress": 0,
      "start_time": "string",
      "status": "string",
      "user_data": "string"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
