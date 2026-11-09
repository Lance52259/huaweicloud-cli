# CreateSecurityPermissionSetMember

添加权限集成员

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/members`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --permission_set_id
    required    string    path    权限集id
  --auto_sync
    optional    boolean    body    是否自动触发同步, 默认false
  --member_id
    optional    string    body    成员id
  --member_name
    optional    string    body    成员名称
  --member_type
    optional    string    body    成员类型, 用户/用户组/工作空间角色, USER, USER_GROUP, WORKSPACE_ROLE
  --workspace
    optional    string    body    工作空间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateSecurityPermissionSetMember --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateSecurityPermissionSetMember --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_sync": true,
    "member_id": "string",
    "member_name": "string",
    "member_type": "USER",
    "workspace": "string"
  },
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateSecurityPermissionSetMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    id
  permission_set_id
    string    权限集id
  project_id
    string    项目id
  instance_id
    string    实例id
  member_type
    string    成员类型, 用户/用户组/工作空间角色(废弃)/集群角色, USER, USER_GROUP, WORKSPACE_ROLE, CLUSTER_ROLE
  member_id
    string    成员id
  member_name
    string    成员名称
  member_status
    string    成员状态, NORMAL, UNFINISHED
  workspace
    string    工作空间(仅工作空间角色需要)
  cluster_type
    string    集群类型(仅集群角色需要), MRS, DWS, DLI
  cluster_id
    string    集群id(仅集群角色需要)
  cluster_name
    string    集群名称(仅集群角色需要)
  create_time
    integer    创建时间
  create_user
    string    创建者
  deadline
    integer    到期时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
