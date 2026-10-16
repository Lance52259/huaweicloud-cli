# ResetRandomPassword

该接口用于给用户重置一个密码。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/users/{{user_id}}/random-password`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户ID。
  --notification_type
    optional    string    query    通知用户类型，现在有“email”和“phone”两种，用","分开，用户为用户激活模式时必须要带上通知类型，以便接收到密码通知。
```

## 请求示例

```bash
hcloud Workspace ResetRandomPassword --cli-profile=profileName --project_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  password
    string    密码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "password": "xxcsafxxA%"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
