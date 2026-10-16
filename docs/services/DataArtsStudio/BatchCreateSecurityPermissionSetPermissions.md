# BatchCreateSecurityPermissionSetPermissions

批量添加权限集的权限

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/permissions/batch-append`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --permission_set_id
    required    string    path    权限集id
  --auto_sync
    optional    boolean    body    是否自动触发同步, 默认false
  --cluster_id
    optional    string    body    集群id
  --cluster_name
    optional    string    body    集群名称
  --column_name
    optional    string    body    列名称
  --database_name
    optional    string    body    数据库名称
  --datasource_type
    optional    string    body    数据源类型, HIVE
  --dw_id
    optional    string    body    数据连接id
  --namespace
    optional    string    body    命名空间。无效参数，待下线。
  --permission_actions.[N]
    optional    array<string>    body    权限操作,ALL,SELECT,UPDATE,CREATE,DROP,ALTER,INDEX,LOCK,READ,WRITE
  --permission_type
    optional    string    body    权限类型, DENY, ALLOW
  --row_level_security
    optional    string    body    行级策略。无效参数，待下线。
  --schema_name
    optional    string    body    模式名称
  --table_name
    optional    string    body    表名称
  --url
    optional    string    body    url路径名称, MRS存算分离或者HIVE指定location场景下使用。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio BatchCreateSecurityPermissionSetPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchCreateSecurityPermissionSetPermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_sync": true,
    "cluster_id": "value",
    "cluster_name": "value",
    "column_name": "value",
    "database_name": "value",
    "datasource_type": "value",
    "dw_id": "value",
    "namespace": "value",
    "permission_actions": [
      {}
    ],
    "permission_type": "value",
    "row_level_security": "value",
    "schema_name": "value",
    "table_name": "value",
    "url": "value"
  },
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchCreateSecurityPermissionSetPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数
  permissions.[N].id
    string    id
  permissions.[N].permission_set_id
    string    权限集id
  permissions.[N].project_id
    string    项目id
  permissions.[N].instance_id
    string    实例id
  permissions.[N].permission_type
    string    权限类型, DENY, ALLOW
  permissions.[N].permission_action
    string    权限操作列表
  permissions.[N].permission_actions.[N]
    array<string>    权限操作,ALL,SELECT,UPDATE,CREATE,DROP,ALTER,INDEX,LOCK,READ,WRITE
  permissions.[N].permission_action_code
    integer    权限操作编码, 位图
  permissions.[N].cluster_id
    string    集群id
  permissions.[N].cluster_name
    string    集群名称
  permissions.[N].datasource_type
    string    数据源类型, HIVE
  permissions.[N].database_name
    string    数据库名称
  permissions.[N].schema_name
    string    模式名称
  permissions.[N].namespace
    string    命名空间
  permissions.[N].table_name
    string    表名称
  permissions.[N].column_name
    string    列名称
  permissions.[N].row_level_security
    string    行级策略
  permissions.[N].sync_status
    string    同步状态,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  permissions.[N].sync_msg
    string    同步信息
  permissions.[N].url
    string    url路径名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permissions": [
    {
      "cluster_id": "4367f185-79d4-41ae-afd5-54d55176aa68",
      "cluster_name": "mrs_3x_autotest_do_not_del",
      "column_name": "*",
      "database_name": "default",
      "datasource_type": "HIVE",
      "id": "511fe36e2cc0e33a094a8bdaa4b73e55",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "namespace": null,
      "permission_action": "SELECT",
      "permission_action_code": 2,
      "permission_actions": [
        "SELECT"
      ],
      "permission_set_id": "fea96c90024711b8bf8d6886407b814b",
      "permission_type": "ALLOW",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "row_level_security": null,
      "schema_name": null,
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "table_name": "*"
    },
    {
      "cluster_id": "4367f185-79d4-41ae-afd5-54d55176aa68",
      "cluster_name": "mrs_3x_autotest_do_not_del",
      "column_name": "*",
      "database_name": "dataarts",
      "datasource_type": "HIVE",
      "id": "511fe36e2cc0e33a094a8bdaa4b73e55",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "namespace": null,
      "permission_action": "SELECT",
      "permission_action_code": 2,
      "permission_actions": [
        "SELECT"
      ],
      "permission_set_id": "fea96c90024711b8bf8d6886407b814b",
      "permission_type": "ALLOW",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "row_level_security": null,
      "schema_name": null,
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "table_name": "*"
    }
  ],
  "total": 2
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
