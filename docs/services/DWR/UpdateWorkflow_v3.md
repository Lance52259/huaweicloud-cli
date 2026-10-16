# UpdateWorkflow

Update Workflow

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/workflows/{{graph_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_name
    required    string    path    工作流名称。
  --parameters.{*}
    optional    string    body    工作流中每个算子待修改参数与待更新的值。
```

## 请求示例

```bash
hcloud DWR UpdateWorkflow/v3 --cli-profile=profileName --project_id=value --graph_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  graph_name
    string    工作流名称。
  graph_urn
    string    工作流的URN。
  last_modified
    string    工作流更新的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "graph_name": "test-graph",
  "graph_urn": "urn:obs:cn-north-5:3f1e6caf808246c68457e660e4bfeb2f:graph:test-graph",
  "last_modified": "2020-08-26T07:37:36.131Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
