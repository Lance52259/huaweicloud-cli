# ListCertificatesByTag

根据标签查询证书列表。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/{{resource_instances}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_instances
    required    string    path    定值为resource_instances。
  --action
    optional    string    body    操作标识（可设置为“filter”或者“count”）。
     - filter：表示过滤。
     - count：表示查询总条数。
  --limit
    optional    integer    body    每页条目数量，取值如下：
    - 10：每页显示10条证书信息。
    - 20：每页显示20条证书信息。
    - 50：每页显示50条证书信息。
  --matches.[N].key
    optional    string    body    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --matches.[N].value
    optional    string    body    标签值。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @
  --not_tags.[N].key
    optional    string    body    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --not_tags.[N].values.[N]
    optional    array<string>    body    标签值列表。
    每个值可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --not_tags_any.[N].key
    optional    string    body    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    标签值列表。
    每个值可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --offset
    optional    integer    body    索引位置，偏移量，从offset指定的下一条数据开始查询。
  --tags.[N].key
    optional    string    body    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --tags.[N].values.[N]
    optional    array<string>    body    标签值列表。
    每个值可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --tags_any.[N].key
    optional    string    body    标签键。
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --tags_any.[N].values.[N]
    optional    array<string>    body    标签值列表。
    每个值可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段。
     - true
     - false
```

## 请求示例

1. 执行 `hcloud SCM ListCertificatesByTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM ListCertificatesByTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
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
    ],
    "tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "resource_instances": "value"
  }
}
```

```bash
hcloud SCM ListCertificatesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  resources.[N].resource_id
    string    证书的资源ID。
  resources.[N].tags.[N].key
    string    标签键。
  resources.[N].tags.[N].value
    string    标签值。
  resources.[N].resource_name
    string    资源名称，默认为空字符串。
  resources.[N].resource_detail.cert_id
    string    证书ID。
  resources.[N].resource_detail.cert_name
    string    证书名称。字符长度为3~63位。
  resources.[N].resource_detail.domain
    string    该证书绑定的域名。
    - 当购买的证书为“单域名”或“泛域名”类型的证书时，请直接填写单域名或泛域名即可。
    - 当购买的证书为“多域名”类型的证书时，需要选择1个域名作为主域名。
    示例：www.example.com
  resources.[N].resource_detail.cert_type
    string    证书类型。
    - OV_SSL_CERT：企业型SSL证书。
    - EV_SSL_CERT：增强型SSL证书。
  resources.[N].resource_detail.cert_brand
    string    证书品牌。GLOBALSIGN：GlobalSign品牌。
  resources.[N].resource_detail.domain_type
    string    域名类型。
    - SINGLE_DOMAIN：单域名类型。
    - MULTI_DOMAIN：多域名类型。
    - WILDCARD：泛域名类型。
  resources.[N].resource_detail.purchase_period
    integer    证书有效期（年）。
  resources.[N].resource_detail.expired_time
    string    证书到期时间，毫秒级时间戳。
  resources.[N].resource_detail.order_status
    string    订单状态。
  resources.[N].resource_detail.domain_num
    integer    域名数量。
    - 当“domain_type”选择的是“SINGLE_DOMAIN”或“WILDCARD”类型的证书时，域名数量取值为“1”。
    - 当“domain_type”选择的是“MULTI_DOMAIN”类型的证书时，域名数量取值范围为“2~250”。
  resources.[N].resource_detail.wildcard_number
    integer    泛域名数量。
  resources.[N].resource_detail.sans
    string    证书绑定的附加域名信息。
  resources.[N].resource_detail.cert_des
    string    证书描述。
  resources.[N].resource_detail.signature_algorithm
    string    签名算法。
  resources.[N].resource_detail.fail_reason
    string    失败原因。
  resources.[N].resource_detail.partner_order_id
    string    订单流水号。
  resources.[N].resource_detail.push_support
    boolean    证书是否支持推送。
  resources.[N].resource_detail.cert_issued_time
    string    证书签发时间，毫秒级时间戳。
  resources.[N].resource_detail.resource_id
    string    资源id。
  resources.[N].resource_detail.unsubscribe_support
    boolean    证书是否支持退订。
  resources.[N].resource_detail.enterprise_project_id
    string    企业项目ID，默认为“0”。
    对于开通企业项目的用户，表示资源处于默认企业项目下。
    对于未开通企业项目的用户，表示资源未处于企业项目下。
  resources.[N].resource_detail.origin_cert_id
    string    初始证书id。
  resources.[N].resource_detail.renewal_cert_id
    string    续费购买证书id。
  resources.[N].resource_detail.auto_renew_status
    integer    自动续费状态。
  resources.[N].resource_detail.remain_cert_number
    integer    剩余证书有效个数。
  resources.[N].resource_detail.auto_deploy_support
    boolean    证书是否支持自动部署。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "scs1664525717891"
    },
    {
      "resource_detail": [
        {
          "auto_deploy_support": false,
          "auto_renew_status": 0,
          "cert_brand": "CFCA",
          "cert_created_time": null,
          "cert_des": null,
          "cert_id": "scs1664525717891",
          "cert_issued_time": 1664528641000,
          "cert_name": "scm-e409cb",
          "cert_type": "OV_SSL_CERT",
          "domain": "www.cfca.com",
          "domain_num": 6,
          "domain_type": "MULTI_DOMAIN",
          "enterprise_project_id": "7c0b1c33-491f-4b87-914a-bb708815b51a",
          "expired_time": 1696064641000,
          "fail_reason": null,
          "multi_domain_type": null,
          "order_status": "ISSUED",
          "origin_cert_id": null,
          "partner_order_id": "TA1664528570549_0573",
          "purchase_period": 1,
          "push_support": false,
          "remain_cert_number": 0,
          "renewal_cert_id": null,
          "resource_id": null,
          "sans": "www.test.com;*.test1.com;*.test2.com;www.test3.com;www.test4.com",
          "signature_algorithm": null,
          "unsubscribe_support": false,
          "wildcard_number": 2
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
    },
    {
      "resource_name": "scm-e409cb"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
