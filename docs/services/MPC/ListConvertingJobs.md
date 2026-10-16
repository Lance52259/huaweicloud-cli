# ListConvertingJobs

查询媒体文件转换任务状态。

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/converting/jobs`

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
  --user_job_id
    optional    string    query    新建媒体文件转换携带的用户jobid
```

## 请求示例

```bash
hcloud MPC ListConvertingJobs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].job_id
    string    任务ID。
  jobs.[N].user_job_id
    string    用户jobid
  jobs.[N].state
    string    任务状态
  jobs.[N].start_time
    string    任务开始时间，样式如 "2020-06-19T01:50:00Z"
  jobs.[N].finish_time
    string    任务结束时间，样式如 "2020-06-19T01:55:00Z"
  jobs.[N].description
    string    任务状态描述，当出现异常时，此字段为异常的原因。
  jobs.[N].error.error_code
    string    错误码。
  jobs.[N].error.error_msg
    string    错误描述。
  jobs.[N].outputs.[N].file_output.bucket
    string    OBS的bucket名称。
  jobs.[N].outputs.[N].file_output.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  jobs.[N].outputs.[N].file_output.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  jobs.[N].outputs.[N].file_output.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  jobs.[N].outputs.[N].file_size
    integer    文件大小。 单位：Byte。hls输出时表示m3u8内所有的TS文件的大小
  jobs.[N].outputs.[N].file_duration
    integer    文件时长，目前转换工具不改变源文件时长，直接取值请求命令中下发的文件时长
  jobs.[N].outputs.[N].file_format
    string    源文件格式
  jobs.[N].request_params.inputs.[N].file_input.bucket
    string    OBS的bucket名称。
  jobs.[N].request_params.inputs.[N].file_input.location
    string    OBS桶所在的区域，且必须与使用的MPC区域保持一致。
  jobs.[N].request_params.inputs.[N].file_input.object
    string    OBS对象路径，遵守OSS Object定义。
    
    - 当用于指示input时,需要指定到具体对象。
    - 当用于指示output时, 只需指定到转码结果期望存放的路径。
  jobs.[N].request_params.inputs.[N].file_input.file_name
    string    文件名，仅用于转封装指定输出名称。
    
    - 当指定了此参数时，输出的对象名为object/file_name 。
    - 当不指定此参数时，输出的对象名为object/xxx，其中xxx由MPC指定。
  jobs.[N].request_params.inputs.[N].file_format
    string    源文件格式
  jobs.[N].request_params.inputs.[N].file_duration
    integer    文件时长
  jobs.[N].request_params.inputs.[N].file_size
    integer    文件大小。 单位：Byte。hls输出时表示m3u8内所有的TS文件的大小
  jobs.[N].request_params.notify_url
    string    回调地址，用于任务结束上报结果。
  jobs.[N].request_params.user_job_id
    string    用户透传上报的任务id，可以根据该字段查询。
  jobs.[N].request_params.user_datas.[N]
    array<string>    用户数据。转换任务在任务结束或查询时透传上报
  total
    integer    满足查询条件的所有结果的总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "description": "string",
      "error": {
        "error_code": "string",
        "error_msg": "string"
      },
      "finish_time": "string",
      "job_id": "string",
      "outputs": [
        {
          "file_duration": 3600,
          "file_format": "HLS",
          "file_output": {
            "bucket": "string",
            "file_name": "string",
            "location": "string",
            "object": "string"
          },
          "file_size": 10485760
        }
      ],
      "request_params": {
        "inputs": [
          {
            "file_duration": 3600,
            "file_format": "MP4",
            "file_input": {
              "bucket": "string",
              "file_name": "string",
              "location": "string",
              "object": "string"
            },
            "file_size": 10485760
          }
        ],
        "notify_url": "string",
        "user_datas": [
          "string"
        ],
        "user_job_id": "string"
      },
      "start_time": "string",
      "state": "SUCCEEDED",
      "user_job_id": "600f77a9672e6946061b4521"
    }
  ],
  "total": 0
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
