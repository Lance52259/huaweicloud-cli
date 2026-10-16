# ExecuteWorkflow

该接口可下发执行指定的任务。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/workflow/{{workflow_id}}/executions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    任务id，从工作流命令列表中获取的工作流id。
```

## 请求示例

```bash
hcloud AOM ExecuteWorkflow/v1 --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_id
    string    执行ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "execution_id": "xxxxxxxx"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009004",
  "error_msg": "auth failed.",
  "http_code": 401
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AOM.31001306",
  "error_msg": "workflow not exist.",
  "http_code": 404
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.31001405",
  "error_msg": "execution internal server error.",
  "http_code": 500
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
