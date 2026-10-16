# ExportGraph

导出图。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`POST 04 /v1.0/{{project_id}}/graphs/{{graph_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --action_id
    required    string    query    图actionId
  --edgeSetName
    required    string    body    导出边文件名。
  --graphExportPath
    required    string    body    图的导出OBS路径。
  --schemaName
    required    string    body    导出元数据文件名。
  --vertexSetName
    required    string    body    导出点文件名。
```

## 请求示例

1. 执行 `hcloud GES ExportGraph/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES ExportGraph/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "edgeSetName": "value",
    "graphExportPath": "value",
    "schemaName": "value",
    "vertexSetName": "value"
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

```bash
hcloud GES ExportGraph/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
  jobId
    string    执行该异步任务的jobId。
    >可以查询jobId查看任务执行状态、获取返回结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobId": "f99f60f1-bba6-4cde-bd1a-ff4bdd1fd500000168232"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "GES.8011",
  "errorMessage": "graph [demo] is not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
