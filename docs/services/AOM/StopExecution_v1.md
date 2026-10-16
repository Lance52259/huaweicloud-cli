# StopExecution

该接口可终止正在执行的任务，指定工作流ID和执行ID去终止对应的任务，返回终止操作状态。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/workflow/{{workflow_id}}/executions/{{execution_id}}/terminate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    string    path    任务执行id。
  --workflow_id
    required    string    path    任务id，从工作流命令列表中获取的工作流id。
```

## 请求示例

```bash
hcloud AOM StopExecution/v1 --cli-profile=profileName --project_id=value --execution_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31001418",
  "error_msg": "The task does not support the current operation.",
  "http_code": 400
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
  "error_msg": "Execution not exist. recordInfo is not exist.",
  "http_code": 404
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.31001405",
  "error_msg": "workflow internal server error.",
  "http_code": 500
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
