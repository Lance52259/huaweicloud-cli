# BatchCreateSecurityPermissionSetMembers

批量添加权限集成员

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/members/batch-create`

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
  --members.[N].member_id
    optional    string    body    成员id
  --members.[N].member_name
    optional    string    body    成员名称
  --members.[N].member_type
    optional    string    body    成员类型, 用户/用户组/工作空间角色, USER, USER_GROUP, WORKSPACE_ROLE
  --members.[N].workspace
    optional    string    body    工作空间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_sync": true,
    "members": [
      {
        "member_id": "string",
        "member_name": "string",
        "member_type": "USER",
        "workspace": "string"
      }
    ]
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
hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
