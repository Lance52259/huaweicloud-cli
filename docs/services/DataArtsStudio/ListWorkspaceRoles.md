# ListWorkspaceRoles

获取工作空间用户角色

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/users/role`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    string    query    实例id
  --workspace_id
    optional    string    query    工作空间id
```

## 请求示例

```bash
hcloud DataArtsStudio ListWorkspaceRoles --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].role_id
    string    角色id
  [N].role_code
    string    角色编码
  [N].role_name
    string    角色名称
  [N].description
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  [
    {
      "description": null,
      "role_code": "admin",
      "role_id": "r00001",
      "role_name": "管理员"
    },
    {
      "description": null,
      "role_code": "developer",
      "role_id": "r00002",
      "role_name": "开发者"
    },
    {
      "description": null,
      "role_code": "operator",
      "role_id": "r00003",
      "role_name": "运维者"
    },
    {
      "description": null,
      "role_code": "viewer",
      "role_id": "r00004",
      "role_name": "访客"
    },
    {
      "description": null,
      "role_code": "deployer",
      "role_id": "r00005",
      "role_name": "部署者"
    }
  ]
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
