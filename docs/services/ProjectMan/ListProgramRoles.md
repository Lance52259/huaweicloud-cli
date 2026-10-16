# ListProgramRoles

查询项目空间的角色

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/roles`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
```

## 请求示例

```bash
hcloud ProjectMan ListProgramRoles --cli-profile=profileName --program_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  program_roles.[N].role_id
    string    角色id
  program_roles.[N].program_id
    string    项目空间id
  program_roles.[N].alias
    string    别名，展示给用户,页面展示
  program_roles.[N].name
    string    角色名称，页面不展示
  program_roles.[N].role_type
    string    角色类型
  program_roles.[N].region
    string    区域region
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "program_roles": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
