# UpdateHttpsPasswordSetting

This API is used to modify the HTTPS authentication mode.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/user/https-password-setting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --https_clone_iam_auth
    required    string    body    **Definition:**
    Whether to use the HTTPS authentication mode: **true** or **false**.
    **Value range:**
    1 to 1,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo UpdateHttpsPasswordSetting/v4 --cli-profile=profileName --https_clone_iam_auth=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    **Definition:**
    Whether to use the HTTPS authentication mode: **true** or **false**.
    **Value range:**
    1 to 1,000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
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
