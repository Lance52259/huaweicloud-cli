# UpdateCertificateV2

修改SSL证书

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apic/certificates/{{certificate_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate_id
    required    string    path    证书的编号
  --cert_content
    required    string    body    证书内容
  --name
    required    string    body    证书名称
  --private_key
    required    string    body    证书私钥
  --algorithm_type
    optional    string    body    证书算法类型：
    - RSA
    - ECC
    - SM2
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  --cert_content_sign
    optional    string    body    签名类型证书内容，仅algorithm_type=SM2时必填
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  --instance_id
    optional    string    body    所属实例ID，当type=instance时必填
  --private_key_sign
    optional    string    body    签名类型私钥内容，仅algorithm_type=SM2时必填
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  --trusted_root_ca
    optional    string    body    信任的根证书CA
    
    [暂不支持](tag:fcs;hcs;g42;Site)
  --type
    optional    string    body    证书可见范围：
    - instance
    - global
    
    编辑证书时不支持修改为其他可见范围
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA UpdateCertificateV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA UpdateCertificateV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "algorithm_type": "RSA",
    "cert_content": "-----BEGIN CERTIFICATE-----THIS IS YOUR CERT CONTENT-----END CERTIFICATE-----",
    "cert_content_sign": "string",
    "instance_id": "f0fa1789-3b76-433b-a787-9892951c620e",
    "name": "cert_demo",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----THIS IS YOUR PRIVATE KEY-----END RSA PRIVATE KEY-----",
    "private_key_sign": "string",
    "trusted_root_ca": "-----BEGIN CERTIFICATE-----THIS IS YOUR CERT CONTENT-----END CERTIFICATE-----",
    "type": "instance"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA UpdateCertificateV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    证书ID
  name
    string    证书名称
  type
    string    证书类型
    
    - global：全局证书
    - instance：实例证书
  instance_id
    string    实例编码
    
    - `type`为`global`时，缺省为common
    - `type`为`instance`时，为实例编码
  project_id
    string    租户项目编号
  common_name
    string    域名
  san.[N]
    array<string>    san扩展域名
  not_after
    string    有效期到
  signature_algorithm
    string    签名算法
  create_time
    string    创建时间
  update_time
    string    更新时间
  algorithm_type
    string    证书算法类型：
    - RSA
    - ECC
    - SM2
    
    [暂不支持](tag:hws;hws_hk;g42;Site)
  is_has_trusted_root_ca
    boolean    是否存在信任的根证书CA。当绑定证书存在trusted_root_ca时为true。
    
    [暂不支持](tag:fcs;hcs;g42;Site)
  version
    integer    版本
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
    string    有效期从
  serial_number
    string    序列号
  issuer.[N]
    array<string>    颁发者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "algorithm_type": "RSA",
  "common_name": "apigtest.xxx.com",
  "country": [
    "Country"
  ],
  "create_time": "2021-08-20T02:03:53Z",
  "id": "a27be832f2e9441c8127fe48e3b5ac67",
  "issuer": [
    "SSL Inc"
  ],
  "locality": [
    "city"
  ],
  "name": "cert_demo",
  "not_after": "2031-08-16T06:36:13Z",
  "not_before": "2019-06-01T00:00:00Z",
  "organization": [
    "company"
  ],
  "organizational_unit": [
    "IT"
  ],
  "san": [
    "apigtest.xxx.com",
    "*.san.com"
  ],
  "serial_number": "13010",
  "signature_algorithm": "SHA256-RSA",
  "state": [
    "state"
  ],
  "update_time": "2021-08-20T02:03:53Z",
  "version": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.3325",
  "error_msg": "The dictionary name already exists"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3093",
  "error_msg": "App quota c900c5612dbe451bb43cbcc49cfaf2f3 does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
