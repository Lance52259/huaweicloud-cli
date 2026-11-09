# ExportAppUserAccessData

创建云应用接入统计导出任务，仅能导出最近30天的数据。创建后根据taskId调用ListExportTasks查询任务状态，调用DownloadExportFile下载导出文件。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/statistics/metrics/app-user-access/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExportAppUserAccessData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportAppUserAccessData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "2022-05-11T11:45:42Z",
    "sort_field": "access_failed_count",
    "sort_type": "DESC",
    "start_time": "2022-05-11T11:45:42Z",
    "username": "xxx"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ExportAppUserAccessData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
