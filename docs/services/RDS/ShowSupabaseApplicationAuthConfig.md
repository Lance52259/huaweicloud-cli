# ShowSupabaseApplicationAuthConfig

查询Auth配置。敏感秘密（smtp_pwd、oauth_client_secret）在响应中省略，非脱敏占位。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-application/{{application_id}}/supabase/auth-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    -
  --application_id
    required    string    path    -
```

## 请求示例

```bash
hcloud RDS ShowSupabaseApplicationAuthConfig --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  allow_redirect_urls
    string    -
  api_external_url
    string    -
  email_oauth_provider
    string    -
  email_oauth_provider.enable_email_auto_confirm
    boolean    -
  email_oauth_provider.enable_email_sign_up
    boolean    -
  email_oauth_provider.smtp_config
    string    -
  email_oauth_provider.smtp_config.smtp_admin_email
    string    -
  email_oauth_provider.smtp_config.smtp_host
    string    -
  email_oauth_provider.smtp_config.smtp_max_frequency
    integer    -
  email_oauth_provider.smtp_config.smtp_port
    integer    -
  email_oauth_provider.smtp_config.smtp_sender_name
    string    -
  email_oauth_provider.smtp_config.smtp_user
    string    -
  email_template_config
    string    -
  email_template_config.mailer_confirmation
    string    -
  email_template_config.mailer_confirmation.subject
    string    -
  email_template_config.mailer_confirmation.url
    string    -
  enable_account_sign_up
    boolean    -
  enable_anonymous_users
    boolean    -
  github_oauth_provider
    string    -
  github_oauth_provider.enable_github
    boolean    -
  github_oauth_provider.oauth_client_id
    string    -
  github_oauth_provider.redirect_uri
    string    -
  site_url
    string    -
  updated_time
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "allow_redirect_urls": "string",
  "api_external_url": "string",
  "email_oauth_provider": {
    "enable_email_auto_confirm": true,
    "enable_email_sign_up": true,
    "smtp_config": {
      "smtp_admin_email": "string",
      "smtp_host": "string",
      "smtp_max_frequency": 0,
      "smtp_port": 0,
      "smtp_sender_name": "string",
      "smtp_user": "string"
    }
  },
  "email_template_config": {
    "mailer_confirmation": {
      "subject": "string",
      "url": "string"
    }
  },
  "enable_account_sign_up": true,
  "enable_anonymous_users": true,
  "github_oauth_provider": {
    "enable_github": true,
    "oauth_client_id": "string",
    "redirect_uri": "string"
  },
  "site_url": "string",
  "updated_time": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
