# ResetServerPassword

This API is used to reset the password of the ECS management account, root or Administrator.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/cloudservers/{{server_id}}/os-reset-password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --reset-password.new_password
    required    string    body    Specifies the new password for logging in to an ECS.
    
    By default, this API does not check password security. To check password security, set is_check_password to true.
    
    A new password must comply with the following rules:
    Consists of 8 to 26 characters.
    Supports the following characters: !@%-_=+[]:./?
    Cannot contain any of the following characters: ¥—— ·~`#&^,{}*();"'<>|\ $
    Contains at least three of the following: uppercase letters, lowercase letters, digits, and allowed special characters.
    Cannot contain username Administrator/root or the username spelled backwards.
    Cannot contain three consecutive characters in username Administrator
  --reset-password.is_check_password
    optional    boolean    body    Specifies whether to check the password complexity. The default value is false.
```

## Examples

```bash
hcloud ECS ResetServerPassword --cli-profile=profileName --project_id=value --server_id=value --reset-password.new_password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
