# ListInstanceRetentionPolicyExecSubTasks

获取老化策略执行任务的镜像版本列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies/{{policy_id}}/executions/{{execution_id}}/tasks/{{task_id}}/subtasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    integer    path    老化策略执行记录ID
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --policy_id
    required    integer    path    老化策略ID
  --task_id
    required    integer    path    任务ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --status
    optional    string    query    状态，可选Initialized、Pending、InProgress、Succeed、Failed、Stopped
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceRetentionPolicyExecSubTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceRetentionPolicyExecSubTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "execution_id": 1,
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value",
    "task_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud SWR ListInstanceRetentionPolicyExecSubTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sub_tasks.[N].id
    integer    子任务ID
  sub_tasks.[N].job_id
    integer    内部任务ID
  sub_tasks.[N].namespace
    string    命名空间名
  sub_tasks.[N].repository
    string    制品仓库
  sub_tasks.[N].tag
    string    制品版本
  sub_tasks.[N].digest
    string    sha256值
  sub_tasks.[N].action
    string    老化动作， DEL
  sub_tasks.[N].status
    string    状态，Initialized、Pending、InProgress、Succeed、Failed、Stopped
  sub_tasks.[N].status_text
    string    状态信息
  sub_tasks.[N].op_time
    string    开始时间
  total
    integer    老化策略执行记录子任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sub_tasks": [
    {
      "digest": "sha256:ad6600f44974db05ec31e84d765923bc34ccc654d62dd915ba208b961fe83425",
      "id": 694,
      "job_id": "cad53dfc907c167edc563ac0",
      "namespace": "retention",
      "op_time": "2021-02-01T03:53:41.4285Z",
      "repository": "cuda-vector-add",
      "status": "Succeed",
      "status_text": "",
      "tag": "with-tools"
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
