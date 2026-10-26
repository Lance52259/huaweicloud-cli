# ListEditingJob

查询剪辑任务的状态。

- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/editing/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --x-language
    optional    string    header    客户端语言
  --end_time
    optional    string    query    结束时间。格式为yyyymmddhhmmss。必须是与时区无关的UTC时间，指定task_id时该参数无效。
  --job_id
    optional    array<string>    query    任务ID。一次最多10个
  --page
    optional    integer    query    分页编号。查询指定“task_id”时，该参数无效。
    
    默认值：0。
  --size
    optional    integer    query    每页记录数。查询指定“task_id”时，该参数无效。
    
    取值范围：[1,100]。
    
    默认值：10。
  --start_time
    optional    string    query    起始时间。格式为yyyymmddhhmmss。必须是与时区无关的UTC时间，指定task_id时该参数无效。
  --status
    optional    string    query    任务执行状态。
    
    取值如下：
    - INIT：初始状态
    - WAITING：待启动
    - PREPROCESSING：处理中
    - SUCCEED：处理成功
    - FAILED：处理失败
    - CANCELED：已取消
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC ListEditingJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListEditingJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "job_id": [
      "value1"
    ],
    "page": 1,
    "size": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC ListEditingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    任务总数
  jobs.[N]
    array<string>    任务列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "create_time": "string",
      "description": "string",
      "edit_task_req": "string",
      "edit_type": [
        "string"
      ],
      "end_time": "string",
      "error_code": "string",
      "job_id": "string",
      "output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "output_file_info": [
        {
          "exec_description": "string",
          "meta_data": {
            "audio_info": [
              {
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
              }
            ],
            "duration": 0,
            "duration_ms": 0,
            "format": "string",
            "manifest_name": "string",
            "md5": "string",
            "size": 0,
            "video_info": {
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
          "output_file_name": "string"
        }
      ],
      "start_time": "string",
      "status": "string",
      "task_id": "string",
      "user_data": "string"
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
