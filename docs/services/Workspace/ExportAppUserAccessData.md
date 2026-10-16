# ExportAppUserAccessData

创建云应用接入统计导出任务，仅能导出最近30天的数据。创建后根据taskId调用ListExportTasks查询任务状态，调用DownloadExportFile下载导出文件。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/statistics/metrics/app-user-access/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    string    body    查询截止时间，格式为：UTC格式，例如"2022-05-11T11:45:42Z"。
  --start_time
    required    string    body    查询起始时间，格式为：UTC格式，例如"2022-05-11T11:45:42Z"。
  --sort_field
    optional    string    body    按照指标进行排序。
    * `access_failed_count` -  按照接入失败数排序
    * `last_access_failed_time` -  按照最近接入失败时间排序
  --sort_type
    optional    string    body    按照指标进行排序的方向;需配合sort_field一起使用。
    * `DESC` - 降序返回数据
    * `ASC` -  升序返回数据
  --username
    optional    string    body    用户名(模糊匹配)。
```

## 请求示例

1. 执行 `hcloud Workspace ExportAppUserAccessData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportAppUserAccessData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExportAppUserAccessData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
