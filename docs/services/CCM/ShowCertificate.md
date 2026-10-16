# ShowCertificate

查询证书详情。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`GET /v1/private-certificates/{{certificate_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    需要查询的私有证书ID。
```

## 请求示例

```bash
hcloud CCM ShowCertificate --cli-profile=profileName --certificate_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate_id
    string    私有证书ID。
  status
    string    证书状态：
      - **ISSUED** : 已签发；
      - **EXPIRED** : 已过期；
      - **REVOKED** : 已吊销。
  issuer_id
    string    父CA证书ID。
  issuer_name
    string    父CA证书名称。
  key_algorithm
    string    密钥算法。
  signature_algorithm
    string    签名算法。
  freeze_flag
    integer    冻结标识:
      - **0** : 非冻结状态；
      - **其它值** : 冻结状态，当前预留。
  gen_mode
    string    证书生成方式：
     - **GENERATE** : PCA系统生成；
     - **IMPORT** : 外部导入；
     - **CSR** : 外部提供CSR，内部CA进行签发，即私钥不在PCA进行托管。
  serial_number
    string    序列号。
  create_time
    integer    证书创建时间，格式为时间戳（毫秒级）。
  delete_time
    integer    证书删除时间，格式为时间戳（毫秒级）。
  not_before
    integer    证书创建时间，格式为时间戳（毫秒级）。
  not_after
    integer    证书到期时间，格式为时间戳（毫秒级）。
  distinguished_name.common_name
    string    证书通用名称（CN），名称只能由"-"、"_"、" "、"."、","、"*"、字母、数字、汉字组成，长度不能超过64位字符。
  distinguished_name.country
    string    国家编码，只能由英文组成，长度为2位字符。
  distinguished_name.state
    string    省市名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  distinguished_name.locality
    string    地区名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  distinguished_name.organization
    string    组织名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  distinguished_name.organizational_unit
    string    组织单元名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  enc_cert_info.enc_serial_number
    string    加密证书序列号。
  enterprise_project_id
    string    企业项目ID，默认为“0”。 对于开通企业项目的用户，表示资源处于默认企业项目下。 对于未开通企业项目的用户，表示资源未处于企业项目下。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_id": "6434f74f-2d13-4e6a-89eb-93ee313f1a43",
  "create_time": 1634295475000,
  "delete_time": null,
  "distinguished_name": {
    "common_name": "test.huawei.com",
    "country": "cn",
    "locality": "guiyang",
    "organization": "hw",
    "organizational_unit": "IT",
    "state": "guizhou"
  },
  "enc_cert_info": {
    "enc_serial_number": "2ad6c3e393a95bf13f95"
  },
  "freeze_flag": 0,
  "gen_mode": "GENERATE",
  "issuer_id": "ef5d84d1-4f52-47d2-b1c8-a91a672487a0",
  "issuer_name": "HW CA",
  "key_algorithm": "RSA4096",
  "not_after": 1665539214000,
  "not_before": 1634295475000,
  "serial_number": "202110151057541266081861",
  "signature_algorithm": "SHA256",
  "status": "ISSUED"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
