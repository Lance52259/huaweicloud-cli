# ListCertificatesByTag

Query the certificate list by tag.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/{{resource_instances}}/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_instances
    required    string    path    Resource instance. The value is resource_instances.
  --action
    optional    string    body    Operation type. Possible values are as follows:
     - filter
     - count: indicates the total number of records to be queried.
  --limit
    optional    integer    body    Number of certificate records on each page. The options are as follows:
    - **10**: 10 certificate records can be displayed on each page.
    - **20**: 20 certificate records can be displayed on each page.
    - **50**: 50 certificate records can be displayed on each page.
  --matches.[N].key
    optional    string    body    Tag key.
    It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
  --matches.[N].value
    optional    string    body    Tag value.
    It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : / = + - @
  --not_tags.[N].key
    optional    string    body    Tag key.
    It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
  --not_tags.[N].values.[N]
    optional    array<string>    body    Tag values.
    It can contain UTF-8 letters, digits, spaces, and the following special characters: _ . : = + - @
  --not_tags_any.[N].key
    optional    string    body    Tag key.
    It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Tag values.
    It can contain UTF-8 letters, digits, spaces, and the following special characters: _ . : = + - @
  --offset
    optional    integer    body    Specifies the offset. The query starts from the next piece of data indexed by this parameter.
  --tags.[N].key
    optional    string    body    Tag key.
    It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
  --tags.[N].values.[N]
    optional    array<string>    body    Tag values.
    It can contain UTF-8 letters, digits, spaces, and the following special characters: _ . : = + - @
  --tags_any.[N].key
    optional    string    body    Tag key.
    It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
  --tags_any.[N].values.[N]
    optional    array<string>    body    Tag values.
    It can contain UTF-8 letters, digits, spaces, and the following special characters: _ . : = + - @
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried. In this case, the **tags**, **tags_any**, **not_tags**, and **not_tags_any** fields are not required.
     - true
     - false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM ListCertificatesByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ListCertificatesByTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "limit": 0,
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "offset": 0,
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM ListCertificatesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records
  resources.[N].resource_id
    string    Whether the certificate can be unsubscribed.
  resources.[N].tags.[N].key
    string    Tag key.
  resources.[N].tags.[N].value
    string    Tag value.
  resources.[N].resource_name
    string    Number of wildcard domain names.
  resources.[N].resource_detail.cert_id
    string    Certificate ID.
  resources.[N].resource_detail.cert_name
    string    Certificate name. The value contains 3 to 63 characters.
  resources.[N].resource_detail.domain
    string    Domain name bound to a certificate.
    - If you purchase a single-domain or wildcard-domain certificate, enter a single domain name or wildcard domain name.
    - If you purchase a multi-domain certificate, you need to select a domain name as the primary domain name.
    Example: www.example.com
  resources.[N].resource_detail.cert_type
    string    Certificate type.
    - OV_SSL_CERT: enterprise SSL certificate.
    - EV_SSL_CERT: enhanced SSL certificate.
  resources.[N].resource_detail.cert_brand
    string    Certificate authority. GLOBALSIGN
  resources.[N].resource_detail.domain_type
    string    Zone type.
    - SINGLE_DOMAIN: single domain name.
    - MULTI_DOMAIN: multi-domain name type.
    - WILDCARD: wildcard domain name.
  resources.[N].resource_detail.purchase_period
    integer    Certificate validity period, in years.
  resources.[N].resource_detail.expired_time
    string    Certificate expiration time, which is a timestamp in milliseconds.
  resources.[N].resource_detail.order_status
    string    Order status.
  resources.[N].resource_detail.domain_num
    integer    Number of domain names.
    - If **domain_type** is set to **SINGLE_DOMAIN** or **WILDCARD**, the value is **1**.
    - If domain_type is set to MULTI_DOMAIN, the value ranges from 2 to 250.
  resources.[N].resource_detail.wildcard_number
    integer    Specifies the list of queried tags. If no tag is matched, an empty array is returned.
  resources.[N].resource_detail.sans
    string    Resource name. This parameter is an empty string by default.
  resources.[N].resource_detail.cert_des
    string    Certificate description.
  resources.[N].resource_detail.signature_algorithm
    string    Additional domain name associated with the certificate
  resources.[N].resource_detail.fail_reason
    string    Failure cause.
  resources.[N].resource_detail.partner_order_id
    string    Sequence number of an order.
  resources.[N].resource_detail.push_support
    boolean    Whether a certificate can be pushed.
  resources.[N].resource_detail.cert_issued_time
    string    Time when a certificate is issued, in milliseconds.
  resources.[N].resource_detail.resource_id
    string    Resource ID.
  resources.[N].resource_detail.unsubscribe_support
    boolean    Signature algorithm
  resources.[N].resource_detail.enterprise_project_id
    string    Enterprise project ID. The default value is **0**.
    For users who have enabled the enterprise project function, this value indicates that resources are in the default enterprise project.
    For users who have not enabled the enterprise project function, this value indicates that resources are not in the default enterprise project.
  resources.[N].resource_detail.origin_cert_id
    string    Initial certificate ID.
  resources.[N].resource_detail.renewal_cert_id
    string    ID of the certificate to be renewed.
  resources.[N].resource_detail.auto_renew_status
    integer    Auto-renewal status.
  resources.[N].resource_detail.remain_cert_number
    integer    Number of remaining valid certificates.
  resources.[N].resource_detail.auto_deploy_support
    boolean    Whether the certificate supports automatic deployment.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 401)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
