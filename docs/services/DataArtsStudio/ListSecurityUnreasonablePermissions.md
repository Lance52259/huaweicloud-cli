# ListSecurityUnreasonablePermissions

查询不合理的权限配置。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/diagnose/unreasonable-permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --diagnose_id
    required    string    query    诊断任务id，通过调用查询数据权限控制模块诊断结果接口获取。
  --datasource_type
    optional    string    query    数据源类型
    - HIVE数据源
    - DWS数据源
    - [DLI数据源](tag:nohcs)
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --user_name
    optional    string    query    用户名。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityUnreasonablePermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityUnreasonablePermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datasource_type": "value",
    "diagnose_id": "value",
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityUnreasonablePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    不合理权限配置总条数。
  unreasonable_permissions.[N].id
    string    权限配置编号。
  unreasonable_permissions.[N].task_id
    string    诊断任务id。
  unreasonable_permissions.[N].user_name
    string    用户名。
  unreasonable_permissions.[N].permission_type
    string    权限类型。
  unreasonable_permissions.[N].permission_action
    string    权限操作。
  unreasonable_permissions.[N].permission_source
    string    权限来源。
  unreasonable_permissions.[N].datasource_type
    string    数据源类型。
  unreasonable_permissions.[N].cluster_name
    string    集群名称。
  unreasonable_permissions.[N].database
    string    数据库名。
  unreasonable_permissions.[N].schema
    string    schema名。
  unreasonable_permissions.[N].table
    string    表名。
  unreasonable_permissions.[N].remark
    string    备注。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "unreasonable_permissions": [
    {
      "cluster_name": "mrs_3x_autotest_do_not_del",
      "database": "default",
      "datasource_type": "HIVE",
      "id": "0d524dab271b4050be7da83eb9d0af85",
      "permission_action": "DROP",
      "permission_source": "拆分后的二层权限",
      "permission_type": "ALLOW",
      "remark": "Other roles except admin are not advised to have the DROP permission.",
      "schema": null,
      "table": "allfuhe",
      "task_id": "6f28400297cc4402adfb13ce7533f996",
      "user_name": "user1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
