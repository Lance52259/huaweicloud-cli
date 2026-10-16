# ListEvaluationProjects

查询评估项目列表。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/evaluation-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --evaluation_project_name
    optional    string    query    评估项目名称（模糊搜索）。
  --evaluation_project_status
    optional    string    query    评估项目状态。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    分页查询的偏移量。
```

## 请求示例

1. 执行 `hcloud UGO ListEvaluationProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UGO ListEvaluationProjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "evaluation_project_name": "value",
    "evaluation_project_status": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud UGO ListEvaluationProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    评估项目总数。
  evaluation_projects.[N].evaluation_project_id
    integer    评估项目ID。
  evaluation_projects.[N].evaluation_project_name
    string    评估项目名称。
  evaluation_projects.[N].evaluation_project_status
    string    评估项目状态。
  evaluation_projects.[N].project_status_detail.object_collection_status
    string    采集的状态。
  evaluation_projects.[N].project_status_detail.object_collection_progress
    string    采集的进度。
  evaluation_projects.[N].project_status_detail.pre_migration_status
    string    评估的状态。
  evaluation_projects.[N].project_status_detail.pre_migration_progress
    string    评估的进度。
  evaluation_projects.[N].source_db_type
    string    源数据库类型。
  evaluation_projects.[N].source_db_version
    string    源数据库版本。
  evaluation_projects.[N].target_db_type
    string    目标数据库类型。
  evaluation_projects.[N].target_db_version
    string    目标数据库版本。
  evaluation_projects.[N].collect_size
    integer    已收集的SQL大小，单位：B。
  evaluation_projects.[N].resource_id
    string    资源ID。
  evaluation_projects.[N].created_time
    string    创建时间。
  evaluation_projects.[N].updated_time
    string    更新时间。
  evaluation_projects.[N].error_reason
    string    失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "evaluation_projects": [
    {
      "collect_size": 4623291,
      "created_time": "2022-06-23T03:34:39Z",
      "error_reason": "",
      "evaluation_project_id": 187,
      "evaluation_project_name": "ugo_best",
      "evaluation_project_status": "PENDING",
      "project_status_detail": {
        "object_collection_status": "COMPLETED",
        "pre_migration_status": "COMPLETED"
      },
      "resource_id": "826c916c-421d-4d9f-a68c-38bc3a9504ad",
      "source_db_type": "ORACLE",
      "source_db_version": "11g",
      "target_db_version": "",
      "updated_time": "2022-06-23T03:34:39Z"
    },
    {
      "collect_size": 2914875,
      "created_time": "2022-06-21T06:58:18Z",
      "error_reason": "",
      "evaluation_project_id": 129,
      "evaluation_project_name": "ugo1_best",
      "evaluation_project_status": "PENDING",
      "project_status_detail": {
        "object_collection_status": "COMPLETED",
        "pre_migration_status": "COMPLETED"
      },
      "resource_id": "c98da3c4-7afb-4b62-85f3-c8cb5f2393ef",
      "source_db_type": "ORACLE",
      "source_db_version": "11g",
      "target_db_version": "",
      "updated_time": "2022-06-21T06:58:18Z"
    }
  ],
  "total_count": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
