# SubscribeCertificate

This API is used to purchase an SSL certificate.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/buy`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agree_privacy_protection
    required    boolean    body    Whether to agree to the privacy agreement. The value can only be true.
    - true: agree
    - false: disagree
  --cert_brand
    required    string    body    Certificate authority. The options are as follows:
    - GEOTRUST(To purchase RapidSSL, please provide this)
    - GLOBALSIGN
    - SYMANTEC
    - CFCA
    - TRUSTASIA
    - VTRUS
  --cert_type
    required    string    body    Certificate type. The options are as follows:
    - DV_SSL_CERT
    - DV_SSL_CERT_BASIC
    - EV_SSL_CERT
    - EV_SSL_CERT_PRO
    - OV_SSL_CERT
    - OV_SSL_CERT_PRO
  --domain_numbers
    required    integer    body    Number of domain names.
    - If **domain_type** is set to **SINGLE_DOMAIN** or **WILDCARD**, the value is **1**.
    - If **domain_type** is set to **MULTI_DOMAIN**, the value ranges from **2 to 100**.
  --domain_type
    required    string    body    Domain name type. The options are as follows:
    - SINGLE_DOMAIN: single domain name.
    - MULTI_DOMAIN: multi-domain name type.
    - WILDCARD: wildcard domain name.
  --effective_time
    required    integer    body    Certificate validity period, in years.
  --order_number
    required    integer    body    Number of purchased certificates. The value ranges from 1 to 100.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. If the enterprise project function is not enabled, you do not need to set this parameter. If the enterprise project function is enabled, you can set this parameter when querying a resource. If this parameter is not specified, the system searches for the required resource in all the enterprise projects that you have permissions for. In this case, the value of **enterprise_project_id** is **all**. The parameter value must meet one of the following requirements:
    - The value is **all**.
    - The value is **0**.
    - The value matches the **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$** regular expression.
  --is_auto_pay
    optional    boolean    body    Whether to enable auto payment.
    - true: enable
    - false: disable
  --order_id
    optional    string    body    Order ID. Used only in combined purchase scenarios.
  --primary_domain_type
    optional    string    body    Primary domain name type in multiple domain names. The value can be:
    - **SINGLE_DOMAIN**: primary single domain name
    - **WILDCARD_DOMAIN**: primary wildcard domain name
  --single_domain_number
    optional    integer    body    Number of additional single domain names.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].value
    optional    string    body    Tag value.
  --wildcard_domain_number
    optional    integer    body    Number of additional wildcard domain names.
```

## Examples

1. Run `hcloud SCM SubscribeCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM SubscribeCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agree_privacy_protection": true,
    "cert_brand": "value",
    "cert_type": "value",
    "domain_numbers": 1,
    "domain_type": "value",
    "effective_time": 1,
    "enterprise_project_id": "value",
    "is_auto_pay": true,
    "order_id": "value",
    "order_number": 1,
    "primary_domain_type": "value",
    "single_domain_number": 1,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "wildcard_domain_number": 1
  }
}
```

```bash
hcloud SCM SubscribeCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID.
  cert.[N].cert_id
    string    Certificate ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cert": [
    {
      "cert_id": "scs1481110651012"
    }
  ],
  "order_id": "CS1803192259ROA8U"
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
