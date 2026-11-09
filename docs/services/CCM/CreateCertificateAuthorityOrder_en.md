# CreateCertificateAuthorityOrder

Buy a CA

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificate-authorities/order`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --charging_mode
    required    integer    body    charge mode:
    - **0** : Yearly/Monthly.
  --cloud_service_type
    required    string    body    Cloud service type. The value is fixed to hws.service.type.ccm.
  --is_auto_renew
    required    integer    body    Auto-renewal： The value 1 indicates auto-renewal is enabled, and the value 0 indicates auto-renewal is disabled.
  --period_num
    required    integer    body    Specifies the number of subscription periods. The value varies with the operation policy, and the default value is **1**.
    - If **period_type** is set to **2**, the value ranges from **1** to **9**.
    - If **period_type** is set to **3**, the value ranges from **1** to **3**.
  --period_type
    required    integer    body    Specifies the subscription period.
    - **2**: monthly subscription
    - **3**: yearly subscription
  --product_infos.[N].cloud_service_type
    required    string    body    Cloud service type. The value is fixed to hws.service.type.ccm.
  --product_infos.[N].resource_spec_code
    required    string    body    Resource specification code. The CA value is ca.duration.
  --product_infos.[N].resource_type
    required    string    body    Resource type. The CA value is hws.resource.type.pca.duration.
  --subscription_num
    required    integer    body    Ordered Quantity
  --enterprise_project_id
    optional    string    body    -| Enterprise project ID. - If the enterprise project function is not enabled, you do not need to set this parameter. - If the enterprise project function is enabled, you can set this parameter when creating a resource. If this parameter is not specified, the resource you create will be put under the default enterprise project (whose project ID is **0**). If you do not have the permission to create resources under the default enterprise project, an error will be reported.
  --is_auto_pay
    optional    integer    body    Whether the fee is automatically deducted from the customer's account balance after an order is submitted. The non-automatic payment mode is used by default
    - **0**: Non-automatic payment
    - **1**: Automatic payment
  --promotion_info
    optional    string    body    Discount information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM CreateCertificateAuthorityOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM CreateCertificateAuthorityOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": 0,
    "cloud_service_type": "string",
    "enterprise_project_id": "string",
    "is_auto_pay": 0,
    "is_auto_renew": 0,
    "period_num": 0,
    "period_type": 0,
    "product_infos": [
      {
        "cloud_service_type": "string",
        "resource_spec_code": "string",
        "resource_type": "string"
      }
    ],
    "promotion_info": "string",
    "subscription_num": 0
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCM CreateCertificateAuthorityOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Specifies the order ID returned after an order is submitted. You can query the order processing progress based on the ID. To query the order processing progress, log in to the management console and choose Billing > My Orders.
  ca_ids.[N]
    array<string>    ID list of the CA certificates.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ca_ids": [
    "4284547e-68ef-4a94-adea-9df1e5d8ad65",
    "211c079c-bab8-41af-8948-c5e2531232c6"
  ],
  "order_id": "CS1803192259ROA8U"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
