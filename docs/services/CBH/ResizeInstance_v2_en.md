# ResizeInstance

This API is used to change a CBH instance.

- Service: CBH (CBH)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cbs/instance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    body    CBH instance ID, in UUID format.
  --attach_disk_size
    optional    integer    body    Additional disk size. Unit: TB
    
    > Note:
    The size of the additional disk and the built-in disk cannot exceed 300 TB.
  --is_auto_pay
    optional    integer    body    Whether an order is automatically paid from your Huawei Cloud account.
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.)
    
    The default value is **0**.
  --new_resource_spec_code
    optional    string    body    ID of the specifications of the CBH instance to be changed, for example:
    - **cbh.basic.50**
    - **cbh.enhance.50**
    
    For details, see "Querying CBH Instance Specifications."
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH ResizeInstance/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH ResizeInstance/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attach_disk_size": 0,
    "is_auto_pay": 0,
    "new_resource_spec_code": "string",
    "server_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH ResizeInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS22xxx82xx5AssGxxx"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
