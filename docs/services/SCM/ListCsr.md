# ListCsr

查询CSR列表。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`GET /v3/scm/csr`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页条目数量，取值如下：
    - 10：每页显示10条证书信息。
    - 20：每页显示20条证书信息。
    - 50：每页显示50条证书信息。
  --name
    optional    string    query    csr名称。
  --offset
    optional    integer    query    偏移量。
  --private_key_algo
    optional    string    query    密钥算法的类型。取值如下：
    - RSA_2048
    - RSA_3072
    - RSA_4096
    - EC_P256
    - EC_P384
    - SM2
```

## 请求示例

1. 执行 `hcloud SCM ListCsr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM ListCsr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "private_key_algo": "value"
  }
}
```

```bash
hcloud SCM ListCsr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  csr_list.[N].id
    string    CSR的ID。
  csr_list.[N].name
    string    CSR名称。
  csr_list.[N].csr
    string    CSR内容。
  csr_list.[N].domain_name
    string    CSR绑定的域名。
  csr_list.[N].sans
    string    CSR绑定的附加域名。
  csr_list.[N].private_key_algo
    string    密钥算法。
  csr_list.[N].usage
    string    CSR用途。
  csr_list.[N].company_country
    string    国家。
  csr_list.[N].company_province
    string    省份。
  csr_list.[N].company_city
    string    城市。
  csr_list.[N].company_name
    string    公司名称。
  csr_list.[N].create_time
    integer    CSR创建时间。
  csr_list.[N].update_time
    integer    CSR更新时间。
  total
    integer    CSR数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "csr_list": [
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
  ],
  "total": 1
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
