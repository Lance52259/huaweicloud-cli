# BatchCreateSecurityPermissionSetMembers

批量添加权限集成员

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission-sets/{{permission_set_id}}/members/batch-create`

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

1. 执行 `hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_sync": true,
    "members": [
      {
        "member_id": "value",
        "member_name": "value",
        "member_type": "value",
        "workspace": "value"
      }
    ]
  },
  "path": {
    "permission_set_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchCreateSecurityPermissionSetMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
