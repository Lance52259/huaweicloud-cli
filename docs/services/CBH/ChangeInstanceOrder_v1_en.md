# ChangeInstanceOrder

This API is used to create a CBH instance specification change order. Before calling this API, call the API for creating a CBH instance. This API is not supported currently.

- Service: CBH (CBH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cbs/{{server_id}}/alter/{{instance_key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_key
    required    string    path    CBH instance key.
  --server_id
    required    string    path    CBH instance ID.
```

## Examples

```bash
hcloud CBH ChangeInstanceOrder/v1 --cli-profile=profileName --project_id=value --instance_key=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "orderId": "CS1909xxxxx5CWNLS"
}
```
### Error response example (HTTP 400)

```json
{
  "description": "The request parameter is invalid.",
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
  "description": "CBH instances not found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
