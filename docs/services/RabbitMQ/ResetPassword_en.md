# ResetPassword

This API is used to reset the password.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/password`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --new_password
    optional    string    body    Use 8 to 32 characters.
    
    Contain at least three of the following character types:
    
    - Uppercase letters
    
    - Lowercase letters
    
    - Digits
    
    - Special characters`~!@#$%^&*()-_=+\\|[{}];:\'\",<.>/? and spaces, and cannot start with a hyphen (-).
```

## Examples

```bash
hcloud RabbitMQ ResetPassword --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
