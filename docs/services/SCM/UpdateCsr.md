# UpdateCsr

更新CSR。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`PUT /v3/scm/csr/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    CSR的ID。
  --name
    required    string    body    CSR名称。
```

## 请求示例

```bash
hcloud SCM UpdateCsr --cli-profile=profileName --id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    CSR的ID。
  name
    string    CSR名称。
  csr
    string    CSR内容。
  domain_name
    string    CSR绑定的域名。
  sans
    string    CSR绑定的附加域名。
  private_key_algo
    string    密钥算法。
  usage
    string    CSR用途。
  company_country
    string    国家。
  company_province
    string    省份。
  company_city
    string    城市。
  company_name
    string    公司名称。
  create_time
    integer    CSR创建时间。
  update_time
    integer    CSR更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "company_city": "北京市",
  "company_country": "CN",
  "company_name": "company",
  "company_province": "北京市",
  "create_time": 1735804566545,
  "domain_name": "xxx.com",
  "id": "48e392628b0f47769e47d91acc7654a5",
  "name": "xxxx",
  "private_key_algo": "RSA_2048",
  "sans": "",
  "update_time": 1735804566545,
  "usage": "ENTERPRISE"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
