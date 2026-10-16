# ResetPassword

This API is used to reset the password of cluster administrator.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/reset-password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose password is to be reset.
  --new_password
    required    string    body    New administrator password for logging in to a data warehouse cluster
    A password must conform to the following rules:
    
    - Contains 8 to 32 characters.
    - Cannot be the same as the username or the username written in reverse order.
    - Contains at least three types of the following:
    
      - Lowercase letters
      - Uppercase letters
      - Digits
      - Special characters: ~!?,.:;-_'"(){}[]/<>@#%^&*+|\=
    - Cannot be the same as previous
      passwords.
    - Cannot be a weak password.
```

## Examples

```bash
hcloud DWS ResetPassword --cli-profile=profileName --project_id=value --cluster_id=value --new_password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
