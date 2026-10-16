# CreateDesktopPoolAuthorizedObjects

该接口用于桌面池授权用户、用户组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --action
    required    string    body    执行动作，ADD：增加授权用户/用户组，REMOVE：移除已授权用户/用户组，CHANGE_PRIVILEGE：修改授权用户/用户组的权限组。
  --objects.[N].created_at
    optional    string    body    创建时间。
  --objects.[N].domain
    optional    string    body    用户/用户组所属域名。
  --objects.[N].object_id
    optional    string    body    用户/用户组id。
  --objects.[N].object_name
    optional    string    body    用户/用户组名称。
  --objects.[N].object_type
    optional    string    body    绑定对象类型枚举。
    
    - USER：用户
    - USER_GROUP：用户组
  --objects.[N].user_group
    optional    string    body    桌面用户所属的用户权限组。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
```

## 请求示例

1. 执行 `hcloud Workspace CreateDesktopPoolAuthorizedObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateDesktopPoolAuthorizedObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "objects": [
      {
        "created_at": "value",
        "domain": "value",
        "object_id": "value",
        "object_name": "value",
        "object_type": "value",
        "user_group": "value"
      }
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateDesktopPoolAuthorizedObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
