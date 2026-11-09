# CreateCluster

This API is used to create a cryptographic service cluster.
> After the API is called, the order ID is returned. You need to pay for the order. The cryptographic service cluster can be created only after the order is paid.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/cluster`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --az
    required    string    body    az
  --charging_mode
    required    integer    body    Billing mode.
    - **0**: Yearly/monthly
  --cluster_name
    required    string    body    Cluster name.
  --is_auto_renew
    required    integer    body    Whether auto-renewal is enabled.
  --period_num
    required    integer    body    Billing cycles.
  --period_product_id
    required    string    body    Product ID.
  --period_resource_spec_code
    required    string    body    Product specification code.
  --period_type
    required    integer    body    Billing cycle type.
    - **2**: monthly
    - **3**: yearly
  --region_id
    required    string    body    Region ID.
  --service_type
    required    string    body    Service type.
    - **ENCRYPT_DECRYPT**: encryption and decryption service
    - **SIGN_VERIFY**: signature and verification service
    - **KMS**: Key Management Service (KMS)
    - **TIMESTAMP**: timestamp service
    - **COLLA_SIGN**: collaborative signature service
    - **OTP**: one-time password (OTP) service
    - **DB_ENCRYPT**: database encryption service
    - **FILE_ENCRYPT**: file encryption service
    - **DIGIT_SEAL**: digital signature service
    - **SSL_VPN**: SSL_VPN service
    - **IAS**: identity authentication service
  --share_type
    required    string    body    Share type.
    - **EXCLUSIVE**: exclusive application
    - **SHARED**: shared application
  --subscription_num
    required    integer    body    Instance quantity.
  --app_id
    optional    string    body    Application ID.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --image_id
    optional    string    body    Image ID.
  --promotion_info
    optional    string    body    Discount.
  --type
    optional    string    body    Instance type.
    - **SINGLE**: single-node
    - **STANDBY**: primary/standby
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS CreateCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS CreateCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "ea04bbba983d461a9ac8759074d5f6e0",
    "az": "AUTO-AZ",
    "charging_mode": 0,
    "cluster_name": "0719",
    "enterprise_project_id": "0",
    "image_id": "00ee2d5f-3f56-4729-8315-b10ed7724324",
    "is_auto_renew": 0,
    "period_num": 1,
    "period_product_id": "OFFI1015101891137228800",
    "period_resource_spec_code": "cpcs.crypto.instance.standard",
    "period_type": 2,
    "promotion_info": "",
    "region_id": "test-region",
    "service_type": "SSL_VPN",
    "share_type": "EXCLUSIVE",
    "subscription_num": 1,
    "type": "SINGLE"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Cluster order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
