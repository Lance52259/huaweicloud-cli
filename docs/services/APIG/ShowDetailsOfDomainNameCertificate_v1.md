# ShowDetailsOfDomainNameCertificate

查看域名下绑定的证书详情。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/api-groups/{{group_id}}/domains/{{domain_id}}/certificate/{{certificate_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    证书的编号
  --domain_id
    required    string    path    域名的编号
  --group_id
    required    string    path    分组的编号
```

## 请求示例

```bash
hcloud APIG ShowDetailsOfDomainNameCertificate/v1 --cli-profile=profileName --certificate_id=value --domain_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  common_name
    string    证书域名
  san.[N]
    array<string>    SAN域名
  version
    string    证书版本
  organization.[N]
    array<string>    公司、组织
  organizational_unit.[N]
    array<string>    部门
  locality.[N]
    array<string>    城市
  state.[N]
    array<string>    省份
  country.[N]
    array<string>    国家
  not_before
    string    证书有效期起始时间
  not_after
    string    证书有效期截止时间
  serial_number
    string    序列号
  issuer.[N]
    array<string>    颁发者
  signature_algorithm
    string    签名算法
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "common_name": "xxx.xxx.xxx",
  "country": [
    "CN"
  ],
  "issuer": [
    "XXX"
  ],
  "locality": [
    "ShenZhen"
  ],
  "not_after": "2029-04-29T11:49:18Z",
  "not_before": "2019-04-29T11:49:18Z",
  "organization": [
    "XXX"
  ],
  "organizational_unit": [
    "XXX"
  ],
  "san": [
    "xxx.xxx.xxx"
  ],
  "serial_number": 0,
  "signature_algorithm": "SHA256-RSA",
  "state": [
    "XXX"
  ],
  "version": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
