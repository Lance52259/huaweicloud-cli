# CreateMergeChannelsTask

创建声道合并任务，合并声道任务支持将每个声道各放一个文件中的片源，合并为单个音频文件。
执行合并声道的源音频文件需要存储在与媒体处理服务同区域的OBS桶中，且该OBS桶已授权。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audio/services/merge_channels/task`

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
  --multi_audio.output.bucket
    optional    string    body    OBS的bucket名称。
  --multi_audio.output.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --multi_audio.output.location
    optional    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --multi_audio.output.object
    optional    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --multi_audio.output_filename
    optional    string    body    输出文件名。
```

## 请求示例

1. 执行 `hcloud MPC CreateMergeChannelsTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateMergeChannelsTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "multi_audio": {
      "audio_files": [
        {
          "input": {
            "bucket": "value",
            "file_name": "value",
            "location": "value",
            "object": "value"
          },
          "tracks_info": [
            {
              "channel_layout": "value",
              "language": "value"
            }
          ]
        }
      ],
      "output": {
        "bucket": "value",
        "file_name": "value",
        "location": "value",
        "object": "value"
      },
      "output_filename": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateMergeChannelsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID。
    如果返回值为200 OK，为接受任务后产生的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "string"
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
