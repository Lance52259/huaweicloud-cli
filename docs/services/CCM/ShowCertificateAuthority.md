# ShowCertificateAuthority

查询CA详情。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`GET /v1/private-certificate-authorities/{{ca_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ca_id
    required    string    path    CA证书ID。
```

## 请求示例

```bash
hcloud CCM ShowCertificateAuthority --cli-profile=profileName --ca_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ca_id
    string    CA证书ID。
  type
    string    CA类型:
      - **ROOT**: 根CA
      - **SUBORDINATE**: 从属CA
  status
    string    CA证书状态：
      - **PENDING** : 待激活，此状态下，不可用于签发证书；
      - **ACTIVED** : 已激活，此状态下，可用于签发证书；
      - **DISABLED** : 已禁用，此状态下，不可用于签发证书；
      - **DELETED** : 计划删除，此状态下，不可用于签发证书；
      - **EXPIRED** : 已过期，此状态下，不可用于签发证书。
  path_length
    integer    CA路径长度。
    > 注：生成的根CA证书，其路径长度不做限制，但本字段在数据库中统一置为7。从属CA的路径长度在创建时由用户指定，缺省值为0。
  issuer_id
    string    父CA证书ID，即签发此证书的CA证书ID。根CA中，此参数为**null**。
  issuer_name
    string    父CA证书名称。根CA中，此参数为**null**。
  key_algorithm
    string    密钥算法。
  signature_algorithm
    string    签名哈希算法。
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
    string    证书序列号。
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
  crl_configuration.enabled
    boolean    是否启用CRL发布功能。
    - **true**
    - **false**
  crl_configuration.crl_name
    string    吊销列表文件名称。
    > 若用户不指定，系统将默认采用当前证书的父CA ID。
  crl_configuration.obs_bucket_name
    string    OBS桶名称。
  crl_configuration.valid_days
    integer    CRL更新周期，单位为"天"。当启用CRL发布功能，为必填项。
  crl_configuration.crl_dis_point
    string    吊销列表分发地址，即对应的OBS桶中的CRL文件地址。
    > 本参数由程序根据crl_name、obs_bucket_name以及OBS地址进行拼接而成。
  enterprise_project_id
    string    企业项目ID，默认为“0”。 对于开通企业项目的用户，表示资源处于默认企业项目下。 对于未开通企业项目的用户，表示资源未处于企业项目下。
  free_quota
    integer    免费证书配额。
  charging_mode
    integer    计费模式:
      - **0** : 包周期；
      - **1** : 按需。
  cluster_id
    string    dhsm集群id。
  domain_id
    string    账号ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ca_id": "4c0e772e-a30c-4029-b929-b7acb04143f7",
  "create_time": 1645148633000,
  "crl_configuration": {
    "crl_dis_point": null,
    "crl_name": null,
    "enabled": false,
    "obs_bucket_name": null,
    "valid_days": null
  },
  "delete_time": null,
  "distinguished_name": {
    "common_name": "Huawei IT Root CA",
    "country": "CN",
    "locality": "shenzhen",
    "organization": "Huawei",
    "organizational_unit": "IT",
    "state": "guangdong"
  },
  "freeze_flag": 0,
  "gen_mode": "CSR",
  "issuer_id": "928bd666-e879-448a-ab54-82f6ae3d81e0",
  "issuer_name": "Huawei IT Root CA",
  "key_algorithm": "RSA",
  "not_after": 1647567892000,
  "not_before": 1645148632000,
  "path_length": 0,
  "serial_number": "202202180143522338893611",
  "signature_algorithm": "SHA384",
  "status": "ACTIVED",
  "type": "SUBORDINATE"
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
