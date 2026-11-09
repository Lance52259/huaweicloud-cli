# UpdateDomainSettings

更新网站登录配置

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/webscan/domains/settings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    optional    string    body    网站域名ID
  --http_headers.{*}
    optional    string    body    设置自定义HTTP请求头
  --login_cookies
    optional    string    body    网站需要登录时，设置登录cookie
  --login_password
    optional    string    body    网站需要登录时，设置登录密码
  --login_url
    optional    string    body    网站需要登录时，设置登录页面
  --login_username
    optional    string    body    网站需要登录时，设置登录用户名
  --verify_url
    optional    string    body    设置用于验证登录是否成功的网址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsInspector UpdateDomainSettings/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector UpdateDomainSettings/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain_id": "2ec0993b8572455aacf14b6f9288b167",
    "http_headers": {
      "{*}": "value"
    },
    "login_cookies": "string",
    "login_password": "string",
    "login_url": "string",
    "login_username": "string",
    "verify_url": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsInspector UpdateDomainSettings/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info_code
    string    状态码:
      * success - 成功
      * failure - 失败
  info_description
    string    返回的提示信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info_code": "success",
  "info_description": "Operation succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
