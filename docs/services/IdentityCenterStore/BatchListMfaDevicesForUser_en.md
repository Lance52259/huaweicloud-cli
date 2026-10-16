# BatchListMfaDevicesForUser

This API is used to list MFA devices of a specified user. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/users/retrieve-mfa-devices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --user_list.[N].identity_store_id
    required    string    body    Globally unique ID of an identity source.
  --user_list.[N].user_id
    required    string    body    Unique user ID.
```

## Examples

1. Run `hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "user_list": [
      {
        "identity_store_id": "value",
        "user_id": "value"
      }
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user_mfa_devices_entry_list": [
    {
      "mfa_devices": [
        {
          "device_id": "m-fd4e4981d8",
          "device_name": "MFA1",
          "display_name": "MFA1",
          "mfa_type": "TOTP",
          "registered_date": 1753862382307
        }
      ],
      "user": {
        "identity_store_id": "d-a23adaabca",
        "user_id": "201dca3f-965b-4311-8830-dc7953aecdcc"
      }
    }
  ]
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
