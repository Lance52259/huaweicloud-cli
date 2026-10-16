# UpdateSecurityPermissionSet

更新权限集

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}`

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
  --description
    optional    string    body    描述
  --managed_cluster_id
    optional    string    body    纳管角色所在集群id（仅纳管类权限集需要）
  --managed_cluster_name
    optional    string    body    纳管角色所在集群名称（仅纳管类权限集需要）
  --managed_role_name
    optional    string    body    纳管角色名称（仅纳管类权限集需要）
  --manager_id
    optional    string    body    管理员id
  --manager_name
    optional    string    body    管理员名称
  --manager_type
    optional    string    body    管理员类型, 用户/用户组, USER, USER_GROUP
  --name
    optional    string    body    名称
  --parent_id
    optional    string    body    父权限集id
  --type
    optional    string    body    权限集类型, COMMON, MRS_MANAGED
```

## 请求示例

1. 执行 `hcloud DataArtsStudio UpdateSecurityPermissionSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateSecurityPermissionSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "managed_cluster_id": "value",
    "managed_cluster_name": "value",
    "managed_role_name": "value",
    "manager_id": "value",
    "manager_name": "value",
    "manager_type": "value",
    "name": "value",
    "parent_id": "value",
    "type": "value"
  },
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateSecurityPermissionSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    编号
  parent_id
    string    父权限集id
  name
    string    名称
  description
    string    描述
  type
    string    权限集类型, COMMON, MRS_MANAGED
  managed_cluster_id
    string    纳管角色所在集群id（仅纳管类权限集需要）
  managed_cluster_name
    string    纳管角色所在集群名称（仅纳管类权限集需要）
  project_id
    string    项目id
  domain_id
    string    租户id
  instance_id
    string    实例id
  manager_id
    string    管理员id
  manager_name
    string    管理员名称
  manager_type
    string    管理员类型
  datasource_type
    string    数据源类型
  sync_status
    string    同步状态,UNKNOWN,NOT_SYNC,SYNCING,SYNC_SUCCESS,SYNC_FAIL
  sync_msg
    string    同步信息
  sync_time
    integer    同步时间
  create_time
    integer    创建时间
  create_user
    string    创建者
  update_time
    integer    更新时间
  update_user
    string    更新者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1698202688247,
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
  "update_time": 1698202688247,
  "update_user": "ei_dayu_y00321344_01"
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
