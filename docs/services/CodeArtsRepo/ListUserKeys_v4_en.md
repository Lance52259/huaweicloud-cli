# ListUserKeys

This API is used to obtain the key list of the current user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/user/keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --query
    optional    string    query    **Definition**
    Title of the key.
    **Range**
    1–2,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo ListUserKeys/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keys.[N].id
    integer    **Definition**:
    Key ID
  keys.[N].title
    string    **Definition**:
    Secret name
    **Value range**:
    1–1,000 characters.
  keys.[N].key
    string    **Definition**
    Public key.
    **Range**
    1–1,000 characters.
  keys.[N].created_at
    string    **Definition**
    Creation time.
    **Range**
    1–1,000 characters.
  total
    integer    **Definition**
    Number of results.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keys": [
    {
      "created_at": "2022-12-14T11:22:57+08:00",
      "id": 2111842119,
      "key": "ssh-rsa AAAAB3...",
      "title": "lssh"
    }
  ],
  "total": 1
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
