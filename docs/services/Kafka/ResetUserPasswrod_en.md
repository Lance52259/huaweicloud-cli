# ResetUserPasswrod

This API is used to reset a user password.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --user_name
    required    string    path    Username.
  --new_password
    optional    string    body    New password.
    
    This parameter is mandatory for resetting a user password.
    
    Cannot be the username or the username spelled backwards.
    Complexity requirements:
    - Contains 8 to 32 characters.
    - Contains at least three of the following character types:
      - Lowercase letters
      - Uppercase letters
      - Digits
      - Special characters include (`~!@#$ %^&*()-_=+\|[{}]:'",<.>/?) and spaces, and cannot start with a hyphen (-).
```

## Examples

```bash
hcloud Kafka ResetUserPasswrod --cli-profile=profileName --project_id=value --instance_id=value --user_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
