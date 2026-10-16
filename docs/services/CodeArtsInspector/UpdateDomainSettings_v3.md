# UpdateDomainSettings

更新网站登录配置

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/webscan/domains/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsInspector UpdateDomainSettings/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector UpdateDomainSettings/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_id": "value",
    "http_headers": {
      "{*}": "value"
    },
    "login_cookies": "value",
    "login_password": "value",
    "login_url": "value",
    "login_username": "value",
    "verify_url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsInspector UpdateDomainSettings/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
