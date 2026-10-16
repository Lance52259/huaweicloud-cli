# ResetPassword

This API is used to reset the password for an instance with SSL enabled.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --new_password
    required    string    body    The password can contain 8 to 32 characters, and must contain at least three types of the following characters:
      - Uppercase letters
      - Lowercase letters
      - Digits
      - Special characters`~!@#$%^&*()-_=+\\|[{}];:\'\"",<.>/? and spaces, and cannot start with a hyphen (-).
```

## Examples

```bash
hcloud Kafka ResetPassword --cli-profile=profileName --project_id=value --instance_id=value --new_password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
