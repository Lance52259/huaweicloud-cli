# CheckWeakPassword

This API is used to check whether a password is a weak password.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/weak-password-verification`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --password
    required    string    body    Password.
```

## Examples

```bash
hcloud DDS CheckWeakPassword --cli-profile=profileName --project_id=value --password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  weak
    boolean    Whether the password is a weak password. The value can be true or false.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "weak": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
