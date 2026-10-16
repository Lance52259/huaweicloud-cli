# CreateAclAccount

This API is used to create an account with read, write, or read-only permissions for a DCS Redis 4.0 or 5.0 instance (except the Redis Cluster type).
 If the default user has enabled password-free access, normal users cannot use the instance. To allow normal users to use the instance, disable password-free access.
 The password of the default user of a single-node or master/standby instance cannot contain colons (:). Otherwise, normal users cannot be created.


- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/accounts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --account_name
    required    string    body    Account name.
     - The value starts with a letter.
     - The value can contain only letters, digits, hyphens (-), and underscores (_).
     - The value can contain 1 to 64 characters.
  --account_password
    required    string    body    Account password.
     - Can be 8 to 64 characters long.
     - Cannot contain the username or reversed username.
     - Contains at least three of the following character types:
     - Lowercase letters
     - Uppercase letters
     - Digits
     - Special characters `~!@#$%^&*()-_=+\|{},<.>/?
  --account_role
    required    string    body    Account permissions.
  --description
    optional    string    body    Account description.
```

## Examples

1. Run `hcloud DCS CreateAclAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS CreateAclAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_name": "value",
    "account_password": "value",
    "account_role": "value",
    "description": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS CreateAclAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4961",
  "error_msg": "Acl account request param invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
