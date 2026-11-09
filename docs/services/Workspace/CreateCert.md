# CreateCert

创建证书。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/certmanager/private-certificate-authorities`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --crl_configuration.enable
    required    boolean    body    是否开启crl配置。
  --crl_configuration.type
    required    string    body    系统生成SYSTEM, 用户自定义CUSTOMIZE。
  --crl_configuration.valid_day
    required    integer    body    更新周期。
  --distinguished_name.common_name
    required    string    body    ca名称。
  --distinguished_name.country
    required    string    body    国家/地区。
  --distinguished_name.locality
    required    string    body    城市。
  --distinguished_name.organization
    required    string    body    公司名称。
  --distinguished_name.organizational_unit
    required    string    body    部门名称。
  --distinguished_name.state
    required    string    body    省份/州。
  --key_algorithm
    required    string    body    密钥对生成算法 RSA-2048 RSA-3072。
  --signature_algorithm
    required    string    body    签名哈希算法 SHA-256 SHA-512。
  --validity.type
    required    string    body    时间单位, YEAR 年。
  --validity.value
    required    integer    body    时间数值。
  --crl_configuration.crl_url
    optional    string    body    当用户自定义时手动输入。
  --validity.start_from
    optional    string    body    证书过期时间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateCert --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateCert --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
    "key_algorithm": "RSA-3072",
    "signature_algorithm": "SHA-256",
    "validity": {
      "start_from": "string",
      "type": "YEAR",
      "value": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateCert --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
