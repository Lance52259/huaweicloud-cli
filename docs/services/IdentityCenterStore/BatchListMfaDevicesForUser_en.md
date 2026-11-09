# BatchListMfaDevicesForUser

This API is used to list MFA devices of a specified user. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/users/retrieve-mfa-devices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "user_list": [
      {
        "identity_store_id": "string",
        "user_id": "string"
      }
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user_mfa_devices_entry_list.[N].mfa_devices.[N].device_id
    string    Unique ID of an MFA device.
  user_mfa_devices_entry_list.[N].mfa_devices.[N].device_name
    string    MFA device name.
  user_mfa_devices_entry_list.[N].mfa_devices.[N].display_name
    string    Display name of an MFA device.
  user_mfa_devices_entry_list.[N].mfa_devices.[N].mfa_type
    string    MFA type.
  user_mfa_devices_entry_list.[N].mfa_devices.[N].registered_date
    integer    Registration time
  user_mfa_devices_entry_list.[N].user
    string    User information.
  user_mfa_devices_entry_list.[N].user.identity_store_id
    string    Globally unique ID of an identity source.
  user_mfa_devices_entry_list.[N].user.user_id
    string    Unique user ID.
```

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
