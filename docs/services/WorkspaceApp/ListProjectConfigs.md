# ListProjectConfigs

查询项目配置列表。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-storages/actions/list-project-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询的大小[1-100]。
  --name
    optional    string    query    查询名称,模糊匹配。
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

```bash
hcloud WorkspaceApp ListProjectConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].project_config_id
    string    项目配置名称。
  items.[N].project_config_name
    string    项目名称。
  items.[N].storage_quota
    integer    存储配额。
  items.[N].is_relevance
    boolean    是否已经关联
  items.[N].cluster_group_id
    string    sfs集群ID。
  items.[N].create_time
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "items": [
    {}
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
