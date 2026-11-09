# ValidateWeakPassword

Weak password verification.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/weak-password-verification`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --password
    required    string    body    Whether the password is a string and weak.
```

## Examples

```bash
hcloud DDM ValidateWeakPassword --cli-profile=profileName --project_id=value --password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_weak_password
    boolean    Whether the password is a weak password. The value can be: true, indicating that the password is a weak password. Such a password is not recommended. false, indicating that the password is not a weak password. Such a password is recommended.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_weak_password": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
