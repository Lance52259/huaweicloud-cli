# ShowDomainDetail

查询域名详情

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/domains/{{domain_id}}/detail`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    域名ID
```

## 请求示例

```bash
hcloud AAD ShowDomainDetail/v2 --cli-profile=profileName --domain_id=value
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
  cname
    string    cname
  domain_status
    string    域名状态 0-正常，1-冻结
  pp_enable
    integer    是否开启pp 0-关闭，1-开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cname": "abc123.huaweisafedns.cn",
  "domain_id": "80d3e3f74266",
  "domain_name": "ab.com",
  "domain_status": 0,
  "pp_enable": 1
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
