# ListUserGpgKeys

This API is used to obtain the **gpg_key** list of the current user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/user/gpg-keys`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --query
    optional    string    query    **Definition**
    Title of the key.
    **Range**
    1–2,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo ListUserGpgKeys/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active": true,
  "created_at": "2025-04-09T17:37:49+08:00",
  "description": "---",
  "emails_with_verified_status": {
    "1@email.com": false
  },
  "fingerprint": "---",
  "id": 116,
  "key": "-----",
  "primary_keyid": "---",
  "subkeys": [
    {
      "fingerprint": "---",
      "gpg_key_id": 116,
      "id": 159,
      "keyid": "---"
    }
  ],
  "title": "test_gpg"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found. Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
