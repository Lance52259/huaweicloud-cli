# ShowProjectConfig

查询项目配置信息。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-storages/actions/project-config/{{cloud_storage_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cloud_storage_id
    required    string    path    云存储ID。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowProjectConfig --cli-profile=profileName --project_id=value --cloud_storage_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_config.project_config_id
    string    项目配置名称。
  project_config.project_config_name
    string    项目名称。
  project_config.storage_quota
    integer    存储配额。
  project_config.is_relevance
    boolean    是否已经关联
  project_config.cluster_group_id
    string    sfs集群ID。
  project_config.create_time
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project_config": {
    "cluster_group_id": "lz01",
    "create_time": "2025-11-10T09:19:53Z",
    "is_relevance": false,
    "project_config_id": "6f080cd7-58d3-4a8e-9835-a2872144d2c4",
    "project_config_name": "aaaa",
    "storage_quota": 1073741824000
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
