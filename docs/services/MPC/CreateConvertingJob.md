# CreateConvertingJob

媒体文件转换，支持缺少视频的分片补充黑屏帧

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/converting/jobs`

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
  --inputs.[N].file_input.bucket
    required    string    body    OBS的bucket名称。
  --inputs.[N].file_input.location
    required    string    body    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  --inputs.[N].file_input.object
    required    string    body    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  --inputs.[N].file_duration
    optional    integer    body    文件时长
  --inputs.[N].file_format
    optional    string    body    源文件格式
  --inputs.[N].file_input.file_name
    optional    string    body    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  --inputs.[N].file_size
    optional    integer    body    文件大小。 单位：Byte。hls输出时表示m3u8内所有的TS文件的大小
  --notify_url
    optional    string    body    回调地址，用于任务结束上报结果。
  --user_datas.[N]
    optional    array<string>    body    用户数据。转换任务在任务结束或查询时透传上报
  --user_job_id
    optional    string    body    用户透传上报的任务id，可以根据该字段查询。
```

## 请求示例

1. 执行 `hcloud MPC CreateConvertingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC CreateConvertingJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "inputs": [
      {
        "file_duration": 1,
        "file_format": "value",
        "file_input": {
          "bucket": "value",
          "file_name": "value",
          "location": "value",
          "object": "value"
        },
        "file_size": 1
      }
    ],
    "notify_url": "value",
    "user_datas": [
      {}
    ],
    "user_job_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MPC CreateConvertingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    接受任务后产生的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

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
