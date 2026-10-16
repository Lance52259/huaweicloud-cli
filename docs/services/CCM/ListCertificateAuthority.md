# ListCertificateAuthority

查询CA列表。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`GET /v1/private-certificate-authorities`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10。
  --name
    optional    string    query    CA证书名称（CN）过滤值，用于获取名称中带有特定值的CA证书集合。
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询。默认值为0。
  --sort_dir
    optional    string    query    排序方向，支持以下值：
    - **DESC** : 降序（默认）
    - **ASC** : 升序
  --sort_key
    optional    string    query    排序属性，目前支持以下属性：
    - **create_time** : 证书创建时间（默认）
    - **common_name** : 证书名称
    - **type** : CA证书类型
    - **not_after** : 证书到期时间
  --status
    optional    string    query    CA证书状态，通过状态过滤证书集合：
    - **PENDING** : 待激活，此状态下，不可用于签发证书；
    - **ACTIVED** : 已激活，此状态下，可用于签发证书；
    - **DISABLED** : 已禁用，此状态下，不可用于签发证书；
    - **DELETED** : 计划删除，此状态下，不可用于签发证书；
    - **EXPIRED** : 已过期，此状态下，不可用于签发证书。
  --type
    optional    string    query    CA证书类型：
    - **ROOT** : 根CA证书
    - **SUBORDINATE** : 从属CA证书
```

## 请求示例

1. 执行 `hcloud CCM ListCertificateAuthority --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM ListCertificateAuthority --skeleton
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
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud CCM ListCertificateAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    CA证书总数。
  certificate_authorities.[N].ca_id
    string    CA证书ID。
  certificate_authorities.[N].type
    string    CA类型:
      - **ROOT**: 根CA
      - **SUBORDINATE**: 从属CA
  certificate_authorities.[N].status
    string    CA证书状态：
      - **PENDING** : 待激活，此状态下，不可用于签发证书；
      - **ACTIVED** : 已激活，此状态下，可用于签发证书；
      - **DISABLED** : 已禁用，此状态下，不可用于签发证书；
      - **DELETED** : 计划删除，此状态下，不可用于签发证书；
      - **EXPIRED** : 已过期，此状态下，不可用于签发证书。
  certificate_authorities.[N].path_length
    integer    CA路径长度。
    > 注：生成的根CA证书，其路径长度不做限制，但本字段在数据库中统一置为7。从属CA的路径长度在创建时由用户指定，缺省值为0。
  certificate_authorities.[N].issuer_id
    string    父CA证书ID，即签发此证书的CA证书ID。根CA中，此参数为**null**。
  certificate_authorities.[N].issuer_name
    string    父CA证书名称。根CA中，此参数为**null**。
  certificate_authorities.[N].key_algorithm
    string    密钥算法。
  certificate_authorities.[N].signature_algorithm
    string    签名哈希算法。
  certificate_authorities.[N].freeze_flag
    integer    冻结标识:
      - **0** : 非冻结状态；
      - **其它值** : 冻结状态，当前预留。
  certificate_authorities.[N].gen_mode
    string    证书生成方式：
     - **GENERATE** : PCA系统生成；
     - **IMPORT** : 外部导入；
     - **CSR** : 外部提供CSR，内部CA进行签发，即私钥不在PCA进行托管。
  certificate_authorities.[N].serial_number
    string    证书序列号。
  certificate_authorities.[N].create_time
    integer    证书创建时间，格式为时间戳（毫秒级）。
  certificate_authorities.[N].delete_time
    integer    证书删除时间，格式为时间戳（毫秒级）。
  certificate_authorities.[N].not_before
    integer    证书创建时间，格式为时间戳（毫秒级）。
  certificate_authorities.[N].not_after
    integer    证书到期时间，格式为时间戳（毫秒级）。
  certificate_authorities.[N].distinguished_name.common_name
    string    证书通用名称（CN），名称只能由"-"、"_"、" "、"."、","、"*"、字母、数字、汉字组成，长度不能超过64位字符。
  certificate_authorities.[N].distinguished_name.country
    string    国家编码，只能由英文组成，长度为2位字符。
  certificate_authorities.[N].distinguished_name.state
    string    省市名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  certificate_authorities.[N].distinguished_name.locality
    string    地区名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过128位字符。
  certificate_authorities.[N].distinguished_name.organization
    string    组织名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  certificate_authorities.[N].distinguished_name.organizational_unit
    string    组织单元名称，名称只能由"-"、"_"、" "、"."、","、字母、数字、汉字组成，长度不能超过64位字符。
  certificate_authorities.[N].crl_configuration.enabled
    boolean    是否启用CRL发布功能。
    - **true**
    - **false**
  certificate_authorities.[N].crl_configuration.crl_name
    string    吊销列表文件名称。
    > 若用户不指定，系统将默认采用当前证书的父CA ID。
  certificate_authorities.[N].crl_configuration.obs_bucket_name
    string    OBS桶名称。
  certificate_authorities.[N].crl_configuration.valid_days
    integer    CRL更新周期，单位为"天"。当启用CRL发布功能，为必填项。
  certificate_authorities.[N].crl_configuration.crl_dis_point
    string    吊销列表分发地址，即对应的OBS桶中的CRL文件地址。
    > 本参数由程序根据crl_name、obs_bucket_name以及OBS地址进行拼接而成。
  certificate_authorities.[N].enterprise_project_id
    string    企业项目ID，默认为“0”。 对于开通企业项目的用户，表示资源处于默认企业项目下。 对于未开通企业项目的用户，表示资源未处于企业项目下。
  certificate_authorities.[N].free_quota
    integer    免费证书配额。
  certificate_authorities.[N].charging_mode
    integer    计费模式:
      - **0** : 包周期；
      - **1** : 按需。
  certificate_authorities.[N].cluster_id
    string    dhsm集群id。
  certificate_authorities.[N].domain_id
    string    账号ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_authorities": [
    {
      "ca_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "create_time": 1646623375000,
      "crl_configuration": {
        "crl_dis_point": null,
        "crl_name": null,
        "enabled": false,
        "obs_bucket_name": null,
        "valid_days": null
      },
      "delete_time": null,
      "distinguished_name": {
        "common_name": "CSR_123",
        "country": "cn",
        "locality": "shanghai",
        "organization": "shanghai",
        "organizational_unit": "shanghai",
        "state": "shanghai"
      },
      "freeze_flag": 0,
      "gen_mode": "GENERATE",
      "issuer_id": null,
      "issuer_name": null,
      "key_algorithm": "EC384",
      "not_after": 1678159435000,
      "not_before": 1646623375000,
      "path_length": 7,
      "serial_number": "202203070322544291829058",
      "signature_algorithm": "SHA384",
      "status": "ACTIVED",
      "type": "ROOT"
    },
    {
      "ca_id": "fb7bd6a6-6a11-4a58-8710-a3c0a620aedc",
      "create_time": 1632797953000,
      "crl_configuration": {
        "crl_dis_point": null,
        "crl_name": null,
        "enabled": false,
        "obs_bucket_name": null,
        "valid_days": null
      },
      "delete_time": null,
      "distinguished_name": {
        "common_name": "pca-ca",
        "country": "CN",
        "locality": "Chengdu",
        "organization": "Huawei",
        "organizational_unit": "CloudBU",
        "state": "Sichuan"
      },
      "freeze_flag": 0,
      "gen_mode": "GENERATE",
      "issuer_id": null,
      "issuer_name": null,
      "key_algorithm": "RSA2048",
      "not_after": 1727492412000,
      "not_before": 1632797952000,
      "path_length": 7,
      "serial_number": "202109280259122080649087",
      "signature_algorithm": "SHA256",
      "status": "ACTIVED",
      "type": "ROOT"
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
