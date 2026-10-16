# ListSecurityMemberTablePermission

查询用户表权限清单

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/member-permission/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --user_id
    required    string    path    IAM用户id
  --cluster_name
    optional    string    query    集群名称
  --database_name
    optional    string    query    数据库名称
  --datasource_type
    optional    string    query    数据源类型,hive,dws[,dli](tag:nohcs)
  --feature
    optional    string    query    权限清单场景类型，PERMISSION_LIST
  --fuzzy_table_name
    optional    string    query    表名（模糊匹配）
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --schema_name
    optional    string    query    schema名称
  --table_name
    optional    string    query    表名称
  --workspace_ids
    optional    array<string>    query    工作空间id列表
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityMemberTablePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityMemberTablePermission --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "user_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "database_name": "value",
    "datasource_type": "value",
    "feature": "value",
    "fuzzy_table_name": "value",
    "limit": 1,
    "offset": 1,
    "schema_name": "value",
    "table_name": "value",
    "workspace_ids": [
      "value1"
    ]
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityMemberTablePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    权限总数
  member_permission_list.[N].permission_set_id
    string    权限集ID
  member_permission_list.[N].permission_source
    string    权限来源：1、权限集名称。2、权限审批
  member_permission_list.[N].permission_actions
    string    权限类别,ALL,SELECT,UPDATE,CREATE,DROP,ALTER,INDEX,LOCK,READ,WRITE
  member_permission_list.[N].url
    string    Hive数据源，指定url权限的策略信息
  member_permission_list.[N].datasource_type
    string    数据源类型
  member_permission_list.[N].cluster_name
    string    集群名
  member_permission_list.[N].database_name
    string    数据库名
  member_permission_list.[N].schema_name
    string    schema名
  member_permission_list.[N].table_name
    string    表名
  member_permission_list.[N].column_name
    string    列名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "member_permission_list": [
    {
      "cluster_name": "mrs_cluster",
      "column_name": "test_column",
      "database_name": "dls",
      "datasource_type": "HIVE",
      "permission_actions": "SELECT",
      "permission_set_id": null,
      "permission_source": "权限审批",
      "schema_name": null,
      "table_name": "dls_hive_samples_101",
      "url": null
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
