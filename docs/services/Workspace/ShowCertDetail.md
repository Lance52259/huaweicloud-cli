# ShowCertDetail

查询ca证书详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/certmanager/private-certificate-authorities/{{cert_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cert_id
    required    string    path    证书id。
```

## 请求示例

```bash
hcloud Workspace ShowCertDetail --cli-profile=profileName --project_id=value --cert_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cert_id
    string    证书id。
  serial_number
    string    序列号。
  type
    string    证书类型。
  apply
    string    证书应用范围。
  distinguished_name.common_name
    string    ca名称。
  distinguished_name.country
    string    国家/地区。
  distinguished_name.state
    string    省份/州。
  distinguished_name.locality
    string    城市。
  distinguished_name.organization
    string    公司名称。
  distinguished_name.organizational_unit
    string    部门名称。
  key_algorithm
    string    密钥对生成算法 RSA-2048 RSA-3072。
  signature_algorithm
    string    签名哈希算法 SHA-256 SHA-512。
  not_before
    string    生效时间。
  not_after
    string    过期时间。
  status
    string    证书状态 DISABLE,ENABLE,EXPIRED,DELETE。
  pem_code
    string    证书pem编码。
  issuer_name
    string    颁发者名字。
  crl_configuration.enable
    boolean    是否开启crl配置。
  crl_configuration.type
    string    系统生成SYSTEM, 用户自定义CUSTOMIZE。
  crl_configuration.crl_url
    string    当用户自定义时手动输入。
  crl_configuration.valid_day
    integer    更新周期。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apply": "VIRTUAL_SMART_CARD",
  "cert_id": "f8bc69a2c3284a19ad647df12741f09c",
  "crl_configuration": {
    "crl_url": "ldap:///CN=hcfactory-AD01-HCFACTORY-CA,CN=AD01-hcfactory,CN=CDP,CN=Public%20Key%20Services,CN=Services,CN=Configuration,DC=hcfactory,DC=huawei,DC=com?certificateRevocationList?base?objectClass=cRLDistributionPoint",
    "enable": true,
    "type": "SYSTEM",
    "valid_day": 3650
  },
  "distinguished_name": {
    "common_name": "api_test",
    "country": "CN",
    "locality": "DongGuan",
    "organization": "Huawei",
    "organizational_unit": "Workspace",
    "state": "GuangDong"
  },
  "issuer_name": "C=CN,ST=SZ,O=Huawei Cloud Computing Technologies Co.\\, Ltd.,CN=urn:huawei:workspace",
  "key_algorithm": "RSA-3072",
  "not_after": "2025-08-01 00:00:00",
  "not_before": "2024-08-01 00:00:00",
  "pem_code": "",
  "serial_number": "string",
  "signature_algorithm": "SHA-256",
  "status": "ENABLE",
  "type": "ROOT, SUBORDINATE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
