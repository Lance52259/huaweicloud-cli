# SwitchCpcsToken

使用aksk换取cpcs token

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dew/cpcs/token/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    optional    string    body    -
```

## 请求示例

```bash
hcloud CPCS SwitchCpcsToken --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  token.app.appName
    string    应用名称
  token.app.appId
    string    应用ID
  token.app.status
    integer    应用状态
  token.expires_at
    string    过期时间
  token.roles.[N].name
    string    角色名称
  token.roles.[N].id
    integer    角色ID
  token.issued_at
    string    签发时间
  token.user.domain.name
    string    主账号名称
  token.user.domain.id
    string    主账号ID
  token.user.name
    string    用户名称
  token.user.id
    string    用户ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "token": {
    "app": {
      "appId": "1f51f268a76648d8a8897b85cb94852d",
      "appName": "1111",
      "status": 0
    },
    "expires_at": "2025-12-10T08:45:17.000000Z",
    "issued_at": "2025-12-10T08:45:17.000000Z",
    "roles": [
      {
        "id": 0,
        "name": "*"
      }
    ],
    "user": {
      "domain": {
        "id": "3bab8e245e854f68af5967c00dd43127",
        "name": "test_domain"
      },
      "id": "6c2a33b1b8474d0dbac0a24297127525",
      "name": "test"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
