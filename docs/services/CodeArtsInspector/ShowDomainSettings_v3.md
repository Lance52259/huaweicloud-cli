# ShowDomainSettings

获取网站登录配置

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/domains/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    query    网站域名ID
```

## 请求示例

```bash
hcloud CodeArtsInspector ShowDomainSettings/v3 --cli-profile=profileName --project_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    网站域名ID
  login_url
    string    网站需要登录时，设置登录页面
  login_username
    string    网站需要登录时，设置登录用户名
  login_password
    string    网站需要登录时，设置登录密码
  login_cookies
    string    网站需要登录时，设置登录cookie
  verify_url
    string    设置用于验证登录是否成功的网址
  http_headers.{*}
    string    设置自定义HTTP请求头
  domain_name
    string    网站域名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "2ec0993b8572455aacf14b6f9288b167",
  "domain_name": "127.0.0.1:8080",
  "http_headers": null,
  "login_cookies": null,
  "login_password": null,
  "login_url": "https://127.0.0.1:8080/login",
  "login_username": null,
  "verify_url": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
