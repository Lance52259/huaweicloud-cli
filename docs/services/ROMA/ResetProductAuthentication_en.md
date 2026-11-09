# ResetProductAuthentication

This API is used to reset product authentication information.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/link/instances/{{instance_id}}/products/{{product_id}}/authentication`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --product_id
    required    integer    path    Product ID.
```

## Examples

```bash
hcloud ROMA ResetProductAuthentication --cli-profile=profileName --project_id=value --instance_id=value --product_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  password
    string    One-model-one-secret or one-device-one-secret password. The password must contain 8 to 32 characters, including at least one digit, one uppercase letter, one lowercase letter, and one special character (~!@#$%^&*()-_=+|[{}];:<>/?).
  user_name
    string    One-model-one-secret or one-device-one-secret username.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "password": "*************",
  "user_name": "4MjxbCl4q461"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-product.resetAuthentication]. Parameter is [productId]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID ff38023c-0854-4779-847d-72528e1f5da5 is correct.",
  "requestId": "72b07918-f6a2-4721-81bf-f3fd5486025e-1619663576836-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
