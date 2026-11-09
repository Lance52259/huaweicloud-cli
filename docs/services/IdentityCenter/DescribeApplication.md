# DescribeApplication

查询应用程序详情。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/applications/{{application_instance_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --application_instance_id
    required    string    path    应用程序实例ID，以app-ins-为前缀
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenter DescribeApplication --cli-profile=profileName --application_instance_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_urn
    string    应用程序URN
  application_provider_urn
    string    应用程序提供商URN
  assignment_config
    string    应用程序是否需要分配
  assignment_config.assignment_required
    boolean    应用程序是否需要分配
  created_date
    integer    创建时间
  description
    string    应用程序描述
  instance_urn
    string    IAM身份中心实例URN
  name
    string    应用程序显示名
  portal_options
    string    门户选项设置
  portal_options.visible
    boolean    应用程序在门户是否可见
  portal_options.visibility
    string    应用程序在门户可见性
  portal_options.sign_in_options
    string    门户登录选项
  portal_options.sign_in_options.origin
    string    IAM身份中心跳转应用程序的方式
  portal_options.sign_in_options.application_url
    string    接受应用程序身份验证请求的Url
  status
    string    状态
  application_account
    string    华为云账号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application_account": "8c1eef3a241945f69c3d3a6b0252e783",
  "application_provider_urn": "IdentityCenter:::applicationProvider:custom-saml",
  "application_urn": "IdentityCenter::8c1eef3a241945f69c3dxxxxx:application:ins-36218e5b4c2c0504/apl-e7f30081e5ff428c",
  "assignment_config": {
    "assignment_required": true
  },
  "created_date": 1752041671967,
  "description": "ApplicationStartUrl",
  "instance_urn": "IdentityCenter::8c1eef3a241945f69c3d3axxxxx:instance:ins-36218e5b4c2c0504",
  "name": "ApplicationStartUrl",
  "portal_options": {
    "sign_in_options": {
      "application_url": "",
      "origin": "IDENTITY_CENTER"
    },
    "visibility": "ENABLED",
    "visible": true
  },
  "status": "ENABLED"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
