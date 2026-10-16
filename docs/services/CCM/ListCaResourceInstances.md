# ListCaResourceInstances

根据标签查询CA列表。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`POST /v1/private-certificate-authorities/resource-instances/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    body    每页条目数量，取值如下：
    - 10：每页显示10条资源信息。
    - 20：每页显示20条资源信息。
    - 50：每页显示50条资源信息。
  --matches.[N].key
    optional    string    body    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --matches.[N].value
    optional    string    body    标签值。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @
  --offset
    optional    integer    body    索引位置，偏移量，从offset指定的下一条数据开始查询。
  --tags.[N].key
    optional    string    body    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --tags.[N].values.[N]
    optional    array<string>    body    标签值列表。
    每个值可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
```

## 请求示例

1. 执行 `hcloud CCM ListCaResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCM ListCaResourceInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": 1,
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  }
}
```

```bash
hcloud CCM ListCaResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_detail
    object    资源详情。
  resources.[N].tags.[N].key
    string    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  resources.[N].tags.[N].value
    string    标签值。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @
  resources.[N].resource_name
    string    资源名称，默认为空字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "806064a8-7478-4657-a8b0-2edc90621235"
    },
    {
      "resource_name": "test"
    },
    {
      "resource_detail": [
        {
          "ca_id": "806064a8-7478-4657-a8b0-2edc90621235",
          "create_time": 1681436805000,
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
          "enc_cert_info": null,
          "enterprise_project_id": "57d71362-6a1a-4f51-8fa9-693bc3c07f43",
          "freeze_flag": 0,
          "gen_mode": "GENERATE",
          "issuer_id": null,
          "issuer_name": null,
          "key_algorithm": "SM2",
          "not_after": 1713059205000,
          "not_before": 1681436805000,
          "path_length": 7,
          "serial_number": "202203070322544291829058",
          "signature_algorithm": "SM3",
          "status": "ACTIVED",
          "type": "ROOT"
        }
      ]
    },
    {
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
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
