# ShowDetailsOfDomainNameCertificateV2

查询域名下绑定的证书详情。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/domains/{{domain_id}}/certificate/{{certificate_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate_id
    required    string    path    证书的编号
  --domain_id
    required    string    path    域名的编号
  --group_id
    required    string    path    分组的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
```

## 请求示例

1. 执行 `hcloud APIG ShowDetailsOfDomainNameCertificateV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ShowDetailsOfDomainNameCertificateV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "certificate_id": "value",
    "domain_id": "value",
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG ShowDetailsOfDomainNameCertificateV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  create_time
    string    创建时间
  update_time
    string    更新时间
  common_name
    string    证书域名
  san.[N]
    array<string>    SAN域名
  version
    integer    证书版本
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
  "issuer": [
    "mkcert development CA"
  ],
  "not_after": "2030-08-04T07:41:19Z",
  "not_before": "2019-06-01T00:00:00Z",
  "organization": [
    "mkcert development certificate"
  ],
  "organizational_unit": [
    "XXX\\\\DESKTOP-L2TFOFH"
  ],
  "san": [
    "www.company.com"
  ],
  "serial_number": "219450666855693268010130472645821723203",
  "signature_algorithm": "SHA256-RSA",
  "version": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:domain_id. Please refer to the support documentation"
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
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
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
