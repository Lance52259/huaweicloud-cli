# ShowPrivileges

查询权限信息接口用于获取用户或角色的权限配置详情。该接口适用于以下场景：当需要验证用户权限分配是否符合安全策略、排查权限异常问题、进行权限审计或系统集成时，管理员可通过此接口获取权限的关联角色、资源范围、操作类型及生效状态等元数据。使用该接口的前提条件是目标权限数据已存在于系统中，调用者需具备权限管理查看权限，且权限管理系统服务正常运行。查询操作完成后，系统将返回权限的完整配置信息（支持分页/过滤），且不会对权限配置或系统运行状态产生影响。若权限数据不存在、用户权限不足或服务异常，接口将返回对应的错误信息（如"404 Not Found"、"403 Forbidden"或"503 Service Unavailable"）。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/privileges/{{name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    path    **参数解释**：权限名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及
```

## 请求示例

```bash
hcloud ModelArts ShowPrivileges --cli-profile=profileName --project_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  isPrivileged
    boolean    **参数解释**：是否具有特权。
    **取值范围**：不涉及。
  policies.[N].id
    string    **参数解释**：权限策略的唯一标识ID。
    **取值范围**：不涉及。
  policies.[N].name
    string    **参数解释**：权限策略的名称。
    **取值范围**：不涉及。
  policies.[N].type
    string    **参数解释**：权限策略的类型。
    **取值范围**：不涉及。
  policies.[N].policy.Version
    string    **参数解释**：权限策略的版本。
    **取值范围**：不涉及。
  policies.[N].policy.Statement.[N].Effect
    string    **参数解释**：权限策略的生效效果。
    **取值范围**：不涉及。
  policies.[N].policy.Statement.[N].Action.[N]
    array<string>    **参数解释**：权限策略的操作列表。
  policies.[N].policy.Statement.[N].Condition.StringEquals.modelarts:sfsPath.[N]
    array<string>    **参数解释**：权限策略中与SFS路径相关的条件。
  policies.[N].policy.Statement.[N].Condition.StringEquals.modelarts:sfsId.[N]
    array<string>    **参数解释**：权限策略中与SFS实例ID相关的条件。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "isPrivileged": true,
  "policies": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
