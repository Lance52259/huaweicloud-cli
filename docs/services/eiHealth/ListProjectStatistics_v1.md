# ListProjectStatistics

获取当前用户所属空间资源统计信息。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud eiHealth ListProjectStatistics/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  projects.[N].id
    string    空间ID。
  projects.[N].name
    string    空间名称。
  projects.[N].role_type
    string    用户所属空间的角色。
  projects.[N].creator
    string    空间所有者。
  projects.[N].create_time
    string    空间创建时间。
  projects.[N].update_time
    string    空间更新时间。
  projects.[N].top_time
    string    空间置顶时间。
  projects.[N].user_statistics.[N].resource_name
    string    统计资源名称
  projects.[N].user_statistics.[N].count
    integer    统计资源值
  projects.[N].total_statistics.[N].resource_name
    string    统计资源名称
  projects.[N].total_statistics.[N].count
    integer    统计资源值
  count
    integer    空间总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "projects": [
    {
      "create_time": "2025-01-02T10:50:59Z",
      "creator": "creator",
      "id": "eihealth_project_id",
      "name": "eihealth_project_name",
      "role_type": "Owner",
      "top_time": "2025-01-02T10:50:59Z",
      "total_statistics": [
        {
          "count": 2,
          "resource_name": "app"
        },
        {
          "count": 2,
          "resource_name": "workflow"
        },
        {
          "count": 3,
          "resource_name": "job"
        },
        {
          "count": 4,
          "resource_name": "drug_job"
        }
      ],
      "update_time": "2025-01-02T10:50:59Z",
      "user_statistics": [
        {
          "count": 1,
          "resource_name": "app"
        },
        {
          "count": 2,
          "resource_name": "workflow"
        },
        {
          "count": 3,
          "resource_name": "job"
        },
        {
          "count": 4,
          "resource_name": "drug_job"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
