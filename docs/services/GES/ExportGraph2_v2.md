# ExportGraph2

导出图。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/{{graph_id}}/export-graph`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --edge_set_name
    required    string    body    导出边文件名。
  --graph_export_path
    required    string    body    图的导出OBS路径。
  --schema_name
    required    string    body    导出元数据文件名。
  --vertex_set_name
    required    string    body    导出点文件名。
  --paginate.enable
    optional    boolean    body    是否开启分页，默认为true，不需要开启分页时，需显示声明为false。
  --paginate.num_thread
    optional    integer    body    按页导出时，并行线程数，默认为8。
  --paginate.row_count_per_file
    optional    integer    body    按页导出时，每个文件最大行数，默认10000000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GES ExportGraph2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES ExportGraph2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "edge_set_name": "string",
    "graph_export_path": "string",
    "paginate": {
      "enable": true,
      "num_thread": 0,
      "row_count_per_file": 0
    },
    "schema_name": "string",
    "vertex_set_name": "string"
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GES ExportGraph2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    执行该异步任务的jobId。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "f99f60f1-bba6-4cde-bd1a-ff4bdd1fd500000168232"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.8011",
  "error_msg": "graph [demo] is not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
