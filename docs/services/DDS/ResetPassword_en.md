# ResetPassword

This API is used to change the password of a database user.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/reset-password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --user_pwd
    required    string    body    Specifies the database password.
    - The value must be 8 to 32 characters in length and contain uppercase letters (A to Z), lowercase letters (a to z), digits (0 to 9), and special characters, such as ~!@#%^*-_=+?
    - Enter a strong password to improve security, preventing security risks such as brute force cracking.
  --db_name
    optional    string    body    Specifies the database name. The default value is "admin".The value must be 1 to 64 characters and can contain only letters (from A to Z or from a to z), digits (from 0 to 9) and hyphens (_).
  --user_name
    optional    string    body    Specifies the database username. The default value is "rwuser".
    - The value must be 1 to 64 characters and can contain only letters (from A to Z or from a to z), digits (from 0 to 9), hyphens (-), and periods (.).
```

## Examples

1. Run `hcloud DDS ResetPassword --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ResetPassword --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_name": "value",
    "user_name": "value",
    "user_pwd": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ResetPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
