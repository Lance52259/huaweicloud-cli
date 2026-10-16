# StartPausingWorkflowExecutions

该接口可对任务进行失败重试、失败跳过、暂停继续操作，返回操作结果。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/workflow/{{workflow_id}}/executions/{{execution_id}}/operation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    string    path    工作流执行ID。
  --workflow_id
    required    string    path    工作流ID，唯一标识，根据project_id和workflow_name生成。
  --action
    required    string    query    对当前节点的操作：失败重试，失败跳过，暂停继续。
    restart可重新执行失败的节点，skip可跳过失败的节点进入下个节点的执行，continue可通过暂停节点进入下一个节点。
  --node_id
    required    string    query    当前节点的id。
```

## 请求示例

1. 执行 `hcloud AOM StartPausingWorkflowExecutions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM StartPausingWorkflowExecutions/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "execution_id": "value",
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "action": "value",
    "node_id": "value"
  }
}
```

```bash
hcloud AOM StartPausingWorkflowExecutions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    结果返回体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009004",
  "error_msg": "auth failed.",
  "http_code": "401"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.31001405",
  "error_msg": "internal server error.",
  "http_code": "500"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
