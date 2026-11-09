# ModifySupabaseApplicationAuthConfig

部分更新：仅更新传入的非空字段，省略字段保留原值（@JsonInclude NON_EMPTY）。
enable_github=false时清空github子字段；enable_email_sign_up=false时清空smtp_config子字段。
秘密字段（smtp_pwd、oauth_client_secret）需通过受控方式输入，show不返回故不会回显覆盖。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-application/{{application_id}}/supabase/auth-config`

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
  --allow_redirect_urls
    optional    string    body    逗号分隔URL，最多10个。
  --api_external_url
    optional    string    body    -
  --email_oauth_provider.enable_email_auto_confirm
    optional    boolean    body    -
  --email_oauth_provider.enable_email_sign_up
    optional    boolean    body    -
  --email_oauth_provider.smtp_config.smtp_admin_email
    optional    string    body    -
  --email_oauth_provider.smtp_config.smtp_host
    optional    string    body    -
  --email_oauth_provider.smtp_config.smtp_max_frequency
    optional    integer    body    -
  --email_oauth_provider.smtp_config.smtp_port
    optional    integer    body    -
  --email_oauth_provider.smtp_config.smtp_pwd
    optional    string    body    秘密，受控输入，show不返回。
  --email_oauth_provider.smtp_config.smtp_sender_name
    optional    string    body    -
  --email_oauth_provider.smtp_config.smtp_user
    optional    string    body    -
  --email_template_config.mailer_confirmation.subject
    optional    string    body    -
  --email_template_config.mailer_confirmation.url
    optional    string    body    -
  --enable_account_sign_up
    optional    boolean    body    -
  --enable_anonymous_users
    optional    boolean    body    -
  --github_oauth_provider.enable_github
    optional    boolean    body    -
  --github_oauth_provider.oauth_client_id
    optional    string    body    -
  --github_oauth_provider.oauth_client_secret
    optional    string    body    秘密，受控输入，show不返回。
  --github_oauth_provider.redirect_uri
    optional    string    body    -
  --site_url
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ModifySupabaseApplicationAuthConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ModifySupabaseApplicationAuthConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allow_redirect_urls": "value",
    "api_external_url": "value",
    "email_oauth_provider": {
      "enable_email_auto_confirm": true,
      "enable_email_sign_up": true,
      "smtp_config": {
        "smtp_admin_email": "value",
        "smtp_host": "value",
        "smtp_max_frequency": 1,
        "smtp_port": 1,
        "smtp_pwd": "value",
        "smtp_sender_name": "value",
        "smtp_user": "value"
      }
    },
    "email_template_config": {
      "mailer_confirmation": {
        "subject": "value",
        "url": "value"
      }
    },
    "enable_account_sign_up": true,
    "enable_anonymous_users": true,
    "github_oauth_provider": {
      "enable_github": true,
      "oauth_client_id": "value",
      "oauth_client_secret": "value",
      "redirect_uri": "value"
    },
    "site_url": "value"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ModifySupabaseApplicationAuthConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
