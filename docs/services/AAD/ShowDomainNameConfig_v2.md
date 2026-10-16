# ShowDomainNameConfig

查看域名配置

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/domains/{{domain_id}}/config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    域名id
  --type
    required    string    query    请求类型 domain、waf
```

## 请求示例

```bash
hcloud AAD ShowDomainNameConfig/v2 --cli-profile=profileName --domain_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    域名id
  domain_name
    string    域名
  real_server_type
    integer    源站类型，0 - 源站IP， 1 - 源站域名
  port_http.[N]
    array<integer>    HTTP端口，与port_https不能同时为空。DDoS高防支持的HTTP端口可在控制台查看。
  port_https.[N]
    array<integer>    HTTPS端口，与port_http不能同时为空。DDoS高防支持的HTTPS端口可在控制台查看。
  real_server
    string    源站ip/源站域名
  pp_enable
    integer    pp是否开启, 1-开启，0-关闭
  overseas_type
    integer    防护区域,0-大陆,1-海外
  tls
    string    tls(请求参数type=waf时)
  cipher
    string    加密套件(请求参数type=waf时)
  http2_enable
    boolean    是否允许http2(请求参数type=waf时)
  header_map
    object    字段转发(请求参数type=waf时)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cipher": "test_1c4b95d27caf",
  "domain_id": "e20b41e07d134afd8aaf24bbb5519068",
  "domain_name": "huabei2.hwddostest.com",
  "header_map": {},
  "http2_enable": false,
  "overseas_type": 0,
  "port_http": [
    80
  ],
  "port_https": [
    443
  ],
  "pp_enable": 0,
  "real_server": "120.46.78.87",
  "real_server_type": 0,
  "tls": "test_42b6a21992e2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
