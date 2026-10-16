# ListEncryptTask

查询独立加密任务状态。返回任务执行结果或当前状态。该API已废弃。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/encryptions`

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
  --end_time
    optional    string    query    结束时间。格式为yyyymmddhhmmss。必须是与时区无关的UTC时间，指定task_id时该参数无效。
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
    optional    string    query    任务状态。
    
    取值如下：
    - WAITING：等待启动
    - PROCESSING：处理中
    - SUCCEEDED：处理成功
    - FAILED：处理失败
    - CANCELED：已取消
  --task_id
    optional    array<string>    query    独立加密任务ID。一次最多10个
```

## 请求示例

1. 执行 `hcloud MPC ListEncryptTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListEncryptTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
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

```bash
hcloud MPC ListEncryptTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_array.[N].task_id
    string    任务Id
  task_array.[N].status
    string    任务执行状态。
    
    取值如下：
    - NO_TASK：无任务
    - WAITING：等待启动
    - PROCESSING：加密中
    - SUCCEEDED：加密成功
    - FAILED：加密失败
    - CANCELED：已删除
  task_array.[N].create_time
    string    加密任务启动时间。
  task_array.[N].end_time
    string    加密任务结束时间。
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
  task_array.[N].output_file_name.[N]
    array<string>    加密生成的文件名，数组类型，可能包含多个，包含加密文件名。
  task_array.[N].user_data
    string    用户数据。
  task_array.[N].description
    string    加密任务描述，当加密出现异常时，此字段为异常的原因。
  is_truncated
    integer    是否截断
  total
    integer    查询结果数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_truncated": 0,
  "task_array": [
    {
      "create_time": 20201119103952,
      "end_time": 20201119104051,
      "input": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "encrypt/m3u8/index.m3u8"
      },
      "output": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "out_gamma/encrypt/001"
      },
      "output_file_name": [
        "index.m3u8"
      ],
      "status": "SUCCEEDED",
      "task_id": 31207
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
