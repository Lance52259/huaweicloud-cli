# CreatePrepaidCloudWaf

This API is used to buy a yearly/monthly-billed cloud WAF instance.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/subscription/purchase/prepaid-cloud-waf`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --is_auto_pay
    required    boolean    body    Whether to enable automatic payment.
     - **false**: no. The order needs to be paid manually.
    - **true**: yes. The order will be paid automatically.
  --is_auto_renew
    required    boolean    body    Whether to enable auto renewal.
     - **true**: Auto renewal is enabled.
     - **false**: Auto renewal is disabled.
  --project_id
    required    string    body    Project ID.
  --region_id
    required    string    body    **Definition**
    Region ID.
    **Constraints**
    Region IDs supported by Huawei Cloud.
    **Range**
    N/A
    **Default Value**
    N/A
  --bandwidth_expack_product_info.resource_size
    optional    integer    body    Number of expansion packages.
  --domain_expack_product_info.resource_size
    optional    integer    body    Number of expansion packages.
  --rule_expack_product_info.resource_size
    optional    integer    body    Number of expansion packages.
  --waf_product_info.period_num
    optional    integer    body    Number of subscription periods.
  --waf_product_info.period_type
    optional    string    body    **Definition**
    Subscription period type, which specifies the unit of the subscription period of a package.
    **Constraints**
    N/A
    **Range**
     - **month**: monthly subscription
     - **year**: yearly subscription
    **Default Value**
    N/A
  --waf_product_info.resource_spec_code
    optional    string    body    WAF specifications.
     - **professional**: standard edition
     - **enterprise**: professional edition
     - **ultimate**: enterprise edition
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreatePrepaidCloudWaf --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreatePrepaidCloudWaf --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_expack_product_info": {
      "resource_size": 0
    },
    "domain_expack_product_info": {
      "resource_size": 0
    },
    "is_auto_pay": true,
    "is_auto_renew": true,
    "project_id": "string",
    "region_id": "string",
    "rule_expack_product_info": {
      "resource_size": 0
    },
    "waf_product_info": {
      "period_num": 0,
      "period_type": "month",
      "resource_spec_code": "string"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF CreatePrepaidCloudWaf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  orderId
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderId": "38ff0cb9a10e4d5293c642bc0350fa6d"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
