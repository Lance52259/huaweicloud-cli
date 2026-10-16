# ListSecurityPermissionSetMembers

查询权限集成员列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/members`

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
  --limit
    optional    integer    query    limit
  --member_name
    optional    string    query    成员名称
  --member_type
    optional    string    query    成员类型,USER,USER_GROUP,WORKSPACE_ROLE
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    排序参数, CREATE_TIME, MEMBER_NAME
  --order_by_asc
    optional    boolean    query    是否升序（仅指定排序参数时有效）
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecurityPermissionSetMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityPermissionSetMembers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "member_name": "value",
    "member_type": "value",
    "offset": 1,
    "order_by": "value",
    "order_by_asc": true
  }
}
```

```bash
hcloud DataArtsStudio ListSecurityPermissionSetMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数
  permission_set_members.[N].id
    string    id
  permission_set_members.[N].permission_set_id
    string    权限集id
  permission_set_members.[N].project_id
    string    项目id
  permission_set_members.[N].instance_id
    string    实例id
  permission_set_members.[N].member_type
    string    成员类型, 用户/用户组/工作空间角色(废弃)/集群角色, USER, USER_GROUP, WORKSPACE_ROLE, CLUSTER_ROLE
  permission_set_members.[N].member_id
    string    成员id
  permission_set_members.[N].member_name
    string    成员名称
  permission_set_members.[N].member_status
    string    成员状态, NORMAL, UNFINISHED
  permission_set_members.[N].workspace
    string    工作空间(仅工作空间角色需要)
  permission_set_members.[N].cluster_type
    string    集群类型(仅集群角色需要), MRS, DWS, DLI
  permission_set_members.[N].cluster_id
    string    集群id(仅集群角色需要)
  permission_set_members.[N].cluster_name
    string    集群名称(仅集群角色需要)
  permission_set_members.[N].create_time
    integer    创建时间
  permission_set_members.[N].create_user
    string    创建者
  permission_set_members.[N].deadline
    integer    到期时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_set_members": [
    {
      "cluster_id": null,
      "cluster_name": null,
      "cluster_type": null,
      "create_time": 1698204793000,
      "create_user": "ei_dayu_y00321344_01",
      "deadline": null,
      "id": "d9ff4b06db43e3d4f81de1e60077a480",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "member_id": "b43927a45a514e93ba70524b28923500",
      "member_name": "common_user",
      "member_status": "NORMAL",
      "member_type": "USER",
      "permission_set_id": "fea96c90024711b8bf8d6886407b814b",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "workspace": null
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
