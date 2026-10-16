# CreatePermissionSet

This API is used to create a permission set in a specified IAM Identity Center instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `POST /v1/instances/{{instance_id}}/permission-sets`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --name
    required    string    body    Name of a permission set.
  --description
    optional    string    body    Description of a permission set.
  --relay_state
    optional    string    body    Used to redirect application users for federated authentication.
  --session_duration
    optional    string    body    Validity period of an application user session in the ISO 8601 standard.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].value
    optional    string    body    Tag value, which can be an empty string but cannot be null.
```

## Examples

1. Run `hcloud IdentityCenter CreatePermissionSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter CreatePermissionSet --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "relay_state": "value",
    "session_duration": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IdentityCenter CreatePermissionSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission_set": {
    "created_date": 1677175760379,
    "description": "Creating a permission set example.",
    "name": "name",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "permission_urn": "IdentityCenter::system:permissionSet:ps-8603aaaaaaaa14bd",
    "relay_state": "",
    "session_duration": "PT1H"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
