# ListExportTasks

查询导出任务列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/export-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_name
    optional    string    query    文件名。
  --is_download
    optional    boolean    query    是否已下载，取值范围：true和false，默认值false。
  --limit
    optional    integer    query    分页大小，取值范围1-100，默认值:20。
  --offset
    optional    integer    query    分页偏移量，默认值：0。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - create_time 创建时间。
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --status
    optional    string    query    导出任务的状态，取值为 CREATING, SUCCESS, FAIL, EXPIRED; CREATING为进行中，SUCCESS为成功，FAIL为失败，EXPIRED为过期。
  --task_id
    optional    string    query    任务id。
```

## 请求示例

1. 执行 `hcloud Workspace ListExportTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListExportTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "file_name": "value",
    "is_download": true,
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud Workspace ListExportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  export_tasks.[N].task_id
    string    导出任务id。
  export_tasks.[N].file_name
    string    导出文件名。
  export_tasks.[N].status
    string    导出任务的状态，取值为 CREATING, SUCCESS, FAIL, EXPIRED; CREATING为进行中，SUCCESS为成功，FAIL为失败，EXPIRED为过期。
  export_tasks.[N].fail_reason
    string    任务失败的原因。
  export_tasks.[N].error_code
    string    任务失败错误码。
  export_tasks.[N].create_time
    string    导出任务的开始时间, utc时间：yyyy-MM-dd'T'HH:mm:ss.SSSZ。
  export_tasks.[N].end_time
    string    导出任务的结束时间, utc时间：yyyy-MM-dd'T'HH:mm:ss.SSSZ。
  export_tasks.[N].is_download
    boolean    是否已下载。
  count
    integer    导出任务总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "export_tasks": [
    {
      "create_time": "2022-03-28'T'00:00:00.000Z",
      "end_time": "2022-03-28'T'00:00:00.000Z",
      "error_code": "string",
      "fail_reason": "string",
      "file_name": "string",
      "is_download": true,
      "status": "CREATING",
      "task_id": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
