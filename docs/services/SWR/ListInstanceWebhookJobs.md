# ListInstanceWebhookJobs

获取触发器执行任务列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/webhook/policies/{{policy_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --policy_id
    required    integer    path    触发器ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --status
    optional    string    query    状态，可选Initialized、Pending、InProgress、Succeed、Failed、Stopped
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceWebhookJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceWebhookJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud SWR ListInstanceWebhookJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    integer    任务ID
  jobs.[N].policy_id
    integer    触发器ID
  jobs.[N].event_type
    string    事件类型
  jobs.[N].notify_type
    string    通知类型
  jobs.[N].status
    string    任务状态
  jobs.[N].status_text
    string    状态原因
  jobs.[N].job_detail
    string    任务详情
  jobs.[N].created_at
    string    创建时间
  jobs.[N].updated_at
    string    更新时间
  total
    integer    触发器执行任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "created_at": "2020-12-02T00:28:06.145239Z",
      "event_type": "SCANNING_COMPLETED",
      "id": 30173,
      "job_detail": "",
      "notify_type": "http",
      "policy_id": 16,
      "status": "running",
      "updated_at": "2020-12-04T09:16:56.339681Z"
    },
    {
      "created_at": "2020-12-02T00:28:02.112598Z",
      "event_type": "PULL_ARTIFACT",
      "id": 30038,
      "job_detail": "",
      "notify_type": "http",
      "policy_id": 16,
      "status": "error",
      "updated_at": "2020-12-04T09:16:56.333639Z"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
