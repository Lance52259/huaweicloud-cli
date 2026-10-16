# UpdateUserInfo

该接口用于修改桌面用户信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户ID。
  --account_expires
    optional    string    body    账户过期时间，0表示永远不过期。
  --active_type
    optional    string    body    激活类型，默认为用户激活。
    * USER_ACTIVATE： 用户激活
    * ADMIN_ACTIVATE： 管理员激活
  --description
    optional    string    body    用户描述。
  --disabled
    optional    boolean    body    账户是否禁用，true表示被禁用，false表示未禁用。
  --enable_change_password
    optional    boolean    body    是否允许修改密码，true表示允许，false表示不允许。
  --next_login_change_password
    optional    boolean    body    下次登录是否需要重置密码，true表示需要重置密码，false表示不需要。
  --password_never_expired
    optional    boolean    body    密码是否永不过期，true表示密码永不过期，false表示密码会过期。
  --user_email
    optional    string    body    用户邮箱。
  --user_info_map
    optional    string    body    用户信息映射，包含用户的服务等级、操作模式和类型。
  --user_phone
    optional    string    body    手机号。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateUserInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateUserInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_expires": "value",
    "active_type": "value",
    "description": "value",
    "disabled": true,
    "enable_change_password": true,
    "next_login_change_password": true,
    "password_never_expired": true,
    "user_email": "value",
    "user_info_map": "value",
    "user_phone": "value"
  },
  "path": {
    "project_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    用户id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "8a2c3f9579d240820179d51e6caf0001"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
