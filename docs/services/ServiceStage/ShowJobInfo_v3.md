# ShowJobInfo

get cas job infomation

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务id，能通过组件操作获取
  --desc
    optional    string    query    排序，true是倒序，false是正序
  --instance_id
    optional    string    query    组件实例id
  --limit
    optional    string    query    限制数量
  --offset
    optional    string    query    偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ShowJobInfo/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowJobInfo/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "desc": "value",
    "instance_id": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage ShowJobInfo/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_count
    integer    -
  job.execution_status
    string    -
  job.job_id
    string    -
  job.job_type
    string    -
  job.rollback_enabled
    boolean    -
  tasks.[N].created_at
    string    -
  tasks.[N].update_at
    string    -
  tasks.[N].messages
    string    -
  tasks.[N].task_id
    string    -
  tasks.[N].task_name
    string    -
  tasks.[N].task_status
    string    -
  tasks.[N].task_type
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "execution_status": "RUNNING",
    "job_id": "string",
    "job_type": "string",
    "rollback_enabled": true
  },
  "task_count": 0,
  "tasks": [
    {
      "created_at": "string",
      "messages": "string",
      "task_id": "string",
      "task_name": "string",
      "task_status": "RUNNING",
      "task_type": "string",
      "update_at": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
