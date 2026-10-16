# ChangeInstanceType

This API is used to change the type of a single-node CBH instance.

- Service: CBH (CBH)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cbs/instance/type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    query    Instance ID.
  --availability_zone
    optional    string    query    AZ name.
    
    For details, see "Obtaining AZs Where CBH Is Available."
  --is_auto_pay
    optional    integer    query    Whether an order is automatically paid from your Huawei Cloud account.
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically charged to your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During the manual payment, you can still modify the discounts and coupons that were automatically selected.)
    - **0**: No. (You need to manually pay for the bill. Discounts and coupons can be used.)
    
    The default value is **0**.
```

## Examples

```bash
hcloud CBH ChangeInstanceType/v2 --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
