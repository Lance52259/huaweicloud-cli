# ShowOauth2UserInfo

用户级Token获取

- 云服务：OrgID（OrgID）
- 接口版本：v1
- 请求方式：`GET /orgid/openapi/v1/oauth2/userinfo`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-OrgID-Authorization
    required    string    header    用户访问凭证，即 user_access_token, 示例值："Bearer u-7f1bcd13fc57d46bac21793a18e560"
```

## 请求示例

```bash
hcloud OrgID ShowOauth2UserInfo --cli-profile=profileName --X-OrgID-Authorization=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tenant
    string    租户code，这里即企业code
  name
    string    用户显示名
  mobile
    string    手机号
  user_name
    string    用户登录账号
  user_id
    string    用户外部id
  email
    string    邮箱
  role
    string    角色，枚举：user或者admin
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "email": "string",
  "mobile": "string",
  "name": "string",
  "role": "string",
  "tenant": "string",
  "user_id": "string",
  "user_name": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string",
  "error_code": "string",
  "error_description": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string",
  "error_code": "string",
  "error_description": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string",
  "error_code": "string",
  "error_description": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
