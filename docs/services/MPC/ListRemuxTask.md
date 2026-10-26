# ListRemuxTask

查询转封装任务状态。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/remux`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --end_time
    optional    string    query    结束时间。格式为yyyymmddhhmmss。必须是与时区无关的UTC时间，指定task_id时该参数无效
  --input_bucket
    optional    string    query    源文件存储桶。
  --input_object
    optional    string    query    源对象名称.
  --page
    optional    integer    query    分页编号。查询指定“task_id”时，该参数无效。
    
    默认值：0。
  --size
    optional    integer    query    每页记录数。查询指定“task_id”时，该参数无效。
    
    取值范围：[1,100]。
    
    默认值：10。
  --start_time
    optional    string    query    起始时间。格式为yyyymmddhhmmss。必须是与时区无关的UTC时间，指定task_id时该参数无效
  --status
    optional    string    query    任务执行状态。
    
    取值如下：
    - INIT：初始状态
    - WAITING：等待启动
    - PROCESSING：处理中
    - SUCCEED：处理成功
    - FAILED：处理失败
    - CANCELED：已取消
  --task_id
    optional    array<string>    query    任务ID。一次最多10个
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC ListRemuxTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListRemuxTask --skeleton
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
    "input_bucket": "value",
    "input_object": "value",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC ListRemuxTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    任务总数
  tasks.[N]
    array<string>    任务列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "complete_ratio": 100,
      "create_time": 20201117021558,
      "description": "The task has completed.",
      "end_time": 20201117021559,
      "input": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "flv/flv.flv"
      },
      "output": {
        "bucket": "obs-apitest-01",
        "file_name": "bf00ba898a3dfb3560a292fd87f790db.mp4",
        "location": "cn-north-5",
        "object": "out_gamma/remux/ucAMb.mp4"
      },
      "output_metadata": {
        "audio": [
          {
            "bitrate": 0,
            "bitrate_bps": 0,
            "channels": 2,
            "sample": 48000
          }
        ],
        "bitrate": 977,
        "duration": 25,
        "duration_ms": 25.48,
        "format": "mp4",
        "size": 3189068,
        "video": [
          {
            "bitrate": 977,
            "bitrate_bps": 1001277,
            "codec": "H.264",
            "frame_rate": 25,
            "height": 1080,
            "width": 1920
          }
        ]
      },
      "output_param": {
        "format": "MP4",
        "remove_meta": false,
        "segment_duration": 5
      },
      "start_time": 20201117021558,
      "status": "SUCCEED",
      "task_id": 10743,
      "user_data": 1795687
    }
  ],
  "total": 1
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
