# AddSshKey

This API is used to add an SSH public key.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/user/keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --key
    optional    string    body    **Definition**
    Key.
    **Range**
    1–1,000 characters.
  --title
    optional    string    body    **Definition**
    Title.
    **Range**
    1–1,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo AddSshKey/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    **Definition**:
    Key ID
  title
    string    **Definition**:
    Secret name
    **Value range**:
    1–1,000 characters.
  key
    string    **Definition**
    Public key.
    **Range**
    1–1,000 characters.
  created_at
    string    **Definition**
    Creation time.
    **Range**
    1–1,000 characters.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2025-06-16T03:05:58+08:00",
  "id": 2112483822,
  "key": null,
  "title": 12312
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
