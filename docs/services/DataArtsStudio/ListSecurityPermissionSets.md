# ListSecurityPermissionSets

查询权限集列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/permission-sets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --datasource_type
    optional    string    query    数据源类型,HIVE
  --limit
    optional    integer    query    limit
  --manager_id
    optional    string    query    管理员id
  --manager_name
    optional    string    query    管理员名称
  --manager_type
    optional    string    query    管理员类型,USER,USER_GROUP
  --name
    optional    string    query    名称
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序参数, NAME,CREATE_TIME,UPDATE_TIME
  --order_by_asc
    optional    boolean    query    是否升序（仅指定排序参数时有效）
  --parent_id
    optional    string    query    父权限集id
  --sync_status
    optional    string    query    同步状态,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  --type_filter
    optional    string    query    权限集类型过滤,TOP_PERMISSION_SET,SUB_PERMISSION_SET,ALL_PERMISSION_SET
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityPermissionSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityPermissionSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datasource_type": "value",
    "limit": 1,
    "manager_id": "value",
    "manager_name": "value",
    "manager_type": "value",
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true,
    "parent_id": "value",
    "sync_status": "value",
    "type_filter": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityPermissionSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数
  permission_sets.[N].id
    string    编号
  permission_sets.[N].parent_id
    string    父权限集id
  permission_sets.[N].name
    string    名称
  permission_sets.[N].description
    string    描述
  permission_sets.[N].type
    string    权限集类型, COMMON, MRS_MANAGED
  permission_sets.[N].managed_cluster_id
    string    纳管角色所在集群id（仅纳管类权限集需要）
  permission_sets.[N].managed_cluster_name
    string    纳管角色所在集群名称（仅纳管类权限集需要）
  permission_sets.[N].project_id
    string    项目id
  permission_sets.[N].domain_id
    string    租户id
  permission_sets.[N].instance_id
    string    实例id
  permission_sets.[N].manager_id
    string    管理员id
  permission_sets.[N].manager_name
    string    管理员名称
  permission_sets.[N].manager_type
    string    管理员类型
  permission_sets.[N].datasource_type
    string    数据源类型
  permission_sets.[N].sync_status
    string    同步状态,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  permission_sets.[N].sync_msg
    string    同步信息
  permission_sets.[N].sync_time
    integer    同步时间
  permission_sets.[N].create_time
    integer    创建时间
  permission_sets.[N].create_user
    string    创建者
  permission_sets.[N].update_time
    integer    更新时间
  permission_sets.[N].update_user
    string    更新者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_sets": [
    {
      "create_time": 1698202688000,
      "create_user": "ei_dayu_y00321344_01",
      "data_connections": null,
      "datasource_type": null,
      "description": "test permission set",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "id": "fea96c90024711b8bf8d6886407b814b",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "managed_cluster_id": null,
      "managed_cluster_name": null,
      "manager_id": "b43927a45a514e93ba70524b28923500",
      "manager_name": "common_user",
      "manager_type": "USER",
      "name": "test_permission_set",
      "parent_id": "0",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "sync_msg": null,
      "sync_status": "NOT_SYNC",
      "sync_time": null,
      "type": "COMMON",
      "update_time": 1698202688000,
      "update_user": "ei_dayu_y00321344_01"
    }
  ],
  "total": 1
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
