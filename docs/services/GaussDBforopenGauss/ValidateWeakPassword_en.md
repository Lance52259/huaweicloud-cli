# ValidateWeakPassword

This API is used to verify the security of the password of the database root user.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/weak-password-verification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --password
    required    string    body    **Definition**:
    Database password.
    **Constraints**:
    N/A
    **Range**:
    The value cannot be left blank. It can consist of 8 to 32 characters, including at least three of the following: uppercase letters, lowercase letters, digits, and special characters. Supported special characters: ~!@#%^\-_=+?,  A strong password helps improve security and mitigate potential threats like brute force attacks.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ValidateWeakPassword --cli-profile=profileName --project_id=value --password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_weak_password
    boolean    **Definition**:
    Whether the password is a weak password.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_weak_password": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
