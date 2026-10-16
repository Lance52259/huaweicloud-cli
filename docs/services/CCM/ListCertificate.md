# ListCertificate

查询私有证书列表。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`GET /v1/private-certificates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10。
  --name
    optional    string    query    私有证书名称，返回名称带有name字段的证书集合。
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询。
  --sort_dir
    optional    string    query    排序方向，支持以下值：
      - **DESC** : 降序（默认）
      - **ASC** : 升序
  --sort_key
    optional    string    query    排序属性，目前支持以下属性：
    - **create_time** : 证书创建时间（默认）
    - **common_name** : 证书名称
    - **issuer_name** : 签发CA名称
    - **not_after** : 证书到期时间
  --status
    optional    string    query    私有证书状态，通过状态过滤证书集合。
      - **ISSUED** : 已签发；
      - **REVOKED** : 已吊销；
      - **EXPIRED** : 已过期。
```

## 请求示例

1. 执行 `hcloud CCM ListCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM ListCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud CCM ListCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    私有证书总数。
  certificates.[N].certificate_id
    string    私有证书ID。
  certificates.[N].status
    string    证书状态：
      - **ISSUED** : 已签发；
      - **EXPIRED** : 已过期；
      - **REVOKED** : 已吊销。
  certificates.[N].issuer_id
    string    父CA证书ID。
  certificates.[N].issuer_name
    string    父CA证书名称。
  certificates.[N].key_algorithm
    string    密钥算法。
  certificates.[N].signature_algorithm
    string    签名算法。
  certificates.[N].freeze_flag
    integer    冻结标识:
      - **0** : 非冻结状态；
      - **其它值** : 冻结状态，当前预留。
  certificates.[N].gen_mode
    string    证书生成方式：
     - **GENERATE** : PCA系统生成；
     - **IMPORT** : 外部导入；
     - **CSR** : 外部提供CSR，内部CA进行签发，即私钥不在PCA进行托管。
  certificates.[N].serial_number
    string    序列号。
  certificates.[N].create_time
    integer    证书创建时间，格式为时间戳（毫秒级）。
  certificates.[N].delete_time
    integer    证书删除时间，格式为时间戳（毫秒级）。
  certificates.[N].not_before
    integer    证书创建时间，格式为时间戳（毫秒级）。
  certificates.[N].not_after
    integer    证书到期时间，格式为时间戳（毫秒级）。
  certificates.[N].distinguished_name.common_name
    string    证书通用名称（CN），名称只能由"-"、"_"、" "、"."、","、"*"、字母、数字、汉字组成，长度不能超过64位字符。
  certificates.[N].distinguished_name.country
    string    国家编码，只能由英文组成，长度为2位字符。
  certificates.[N].distinguished_name.state
    string    省市名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  certificates.[N].distinguished_name.locality
    string    地区名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  certificates.[N].distinguished_name.organization
    string    组织名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  certificates.[N].distinguished_name.organizational_unit
    string    组织单元名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  certificates.[N].enc_cert_info.enc_serial_number
    string    加密证书序列号。
  certificates.[N].enterprise_project_id
    string    企业项目ID，默认为“0”。 对于开通企业项目的用户，表示资源处于默认企业项目下。 对于未开通企业项目的用户，表示资源未处于企业项目下。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificates": [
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
      "issuer_name": "12",
      "key_algorithm": "RSA4096",
      "not_after": 1665539214000,
      "not_before": 1634295475000,
      "serial_number": "202110151057541266081861",
      "signature_algorithm": "SHA256",
      "status": "ISSUED"
    },
    {
      "certificate_id": "1cbb5a52-806b-469c-b182-7446e1851a1c",
      "create_time": 1634110316000,
      "delete_time": null,
      "distinguished_name": {
        "common_name": "hr.huawei.com",
        "country": "cn",
        "locality": "chengdu",
        "organization": "hw",
        "organizational_unit": "HR",
        "state": "sichuan"
      },
      "enc_cert_info": {
        "enc_serial_number": "448ad305b90e0a266e9"
      },
      "freeze_flag": 0,
      "gen_mode": "GENERATE",
      "issuer_id": "ef5d84d1-4f52-47d2-b1c8-a91a672487a0",
      "issuer_name": "12",
      "key_algorithm": "RSA4096",
      "not_after": 1665539214000,
      "not_before": 1634110315000,
      "serial_number": "202110130731541908887138",
      "signature_algorithm": "SHA256",
      "status": "ISSUED"
    }
  ],
  "total": 2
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
