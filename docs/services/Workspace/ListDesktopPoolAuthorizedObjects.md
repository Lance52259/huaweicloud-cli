# ListDesktopPoolAuthorizedObjects

该接口用于查询指定桌面池授权的用户、用户组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools/{{pool_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。取值范围0-100，默认值是10。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
```

## 请求示例

```bash
hcloud Workspace ListDesktopPoolAuthorizedObjects --cli-profile=profileName --project_id=value --pool_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  objects.[N].object_type
    string    绑定对象类型枚举。
    
    - USER：用户
    - USER_GROUP：用户组
  objects.[N].object_id
    string    用户/用户组id。
  objects.[N].object_name
    string    用户/用户组名称。
  objects.[N].domain
    string    用户/用户组所属域名。
  objects.[N].user_group
    string    桌面用户所属的用户权限组。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  objects.[N].created_at
    string    创建时间。
  total_count
    integer    满足条件的用户、用户组总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "objects": [
    {
      "created_at": "2022-05-11T11:45:42.000Z",
      "object_id": "object_id",
      "object_name": "2b31e-d520xxxx-xxebedb6-e57xxxxxx",
      "object_type": "USER",
      "user_group": "administrators"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
