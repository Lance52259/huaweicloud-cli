# BatchResetServersPassword

This API is used to reset the passwords of the ECS management account, root or Administrator, in a batch.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/cloudservers/os-reset-passwords`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --new_password
    required    string    body    Specifies the new password.
    
    This field is mandatory only if dry_run is set to false.
    
    A new password must comply with the following rules:
    
    - Consists of 8 to 26 characters.
    - Supports the following characters: !@%-_=+[]:./?
    - Cannot contain any of the following characters: ~`#&^,{}*();"'<>|\$
    - Contains at least three of the following: uppercase letters, lowercase letters, digits, and allowed special characters.
    - Cannot contain username Administrator/root or the username spelled backwards.
    - Cannot contain three consecutive characters in username Administrator
  --servers.[N].id
    required    string    body    ECS Instance ID
  --dry_run
    optional    boolean    body    Specifies whether to check the request and reset ECS passwords.
    
    - true: indicates that only the password reset request is sent and the passwords for logging in to the ECSs will not be reset. Check items include mandatory parameters, request format, and service restrictions. If the check fails, the system returns an error. If the check result is as expected, the system properly responds.
    - false: indicates that only the password reset request is sent and the passwords for logging in to the ECSs will be reset if the check result is as expected.
    
    The default value is false.
```

## Examples

```bash
hcloud ECS BatchResetServersPassword --cli-profile=profileName --project_id=value --new_password=value --servers.[N].id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  response.[N].id
    string    ECS Instance ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "response": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19"
    },
    {
      "id": "516fb98f-46ca-475e-917e-2563e5a8cd12"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
