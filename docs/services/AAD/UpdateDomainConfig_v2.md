# UpdateDomainConfig

修改域名配置

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`PUT /v2/aad/domains/{{domain_id}}/config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    域名id
  --real_server
    required    string    body    源站ip/源站域名
  --real_server_type
    required    integer    body    源站类型。 0 - 源站IP， 1 - 源站域名。
  --cert_name
    optional    string    body    证书名称
  --overseas_type
    optional    string    body    防护区域：0-中国大陆、1-中国大陆外
  --port_http.[N]
    optional    array<integer>    body    HTTP端口，与port_https不能同时为空。DDoS高防支持的HTTP端口可用ListDomainPort接口查询。
  --port_https.[N]
    optional    array<integer>    body    HTTPS端口，与port_http不能同时为空。DDoS高防支持的HTTPS端口可用ListDomainPort接口查询。
```

## 请求示例

1. 执行 `hcloud AAD UpdateDomainConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdateDomainConfig/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cert_name": "value",
    "overseas_type": "value",
    "port_http": [
      {}
    ],
    "port_https": [
      {}
    ],
    "real_server": "value",
    "real_server_type": 1
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud AAD UpdateDomainConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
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
