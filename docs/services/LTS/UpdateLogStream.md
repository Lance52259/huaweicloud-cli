# UpdateLogStream

该接口用于修改指定日志流下的日志存储时长。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/groups/{{log_group_id}}/streams-ttl/{{log_stream_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --log_group_id
    required    string    path    日志组ID，获取方式请参见：获取帐号ID、项目ID、日志组ID、日志流ID。
    
    缺省值：None
    最小长度：36
    最大长度：36
  --log_stream_id
    required    string    path    日志流ID，获取方式请参见：获取帐号ID、项目ID、日志组ID、日志流ID。
    
    缺省值：None
    最小长度：36
    最大长度：36
  --ttl_in_days
    required    integer    body    日志存储时间（天）。
  --tags.[N].key
    optional    string    body    标签键
  --tags.[N].value
    optional    string    body    标签值
  --whether_log_storage
    optional    boolean    body    日志是否存储
```

## 请求示例

1. 执行 `hcloud LTS UpdateLogStream --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateLogStream --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl_in_days": 1,
    "whether_log_storage": true
  },
  "path": {
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS UpdateLogStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "creation_time": "number",
  "log_topic_id": "string",
  "log_topic_name": "string",
  "ttl_in_days": 8
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.0009",
  "error_msg": "Failed to validate the request body"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0001",
  "error_msg": "Invalid projectId"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0204",
  "error_msg": "Failed to update log stream"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
