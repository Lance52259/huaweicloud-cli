# ResetAdministrator

If it is the first time to call this API, it is used to create an administrator and reset its password for a DDM instance. Then this API can only be used to update the administrator password.

- Service: DDM (DDM)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/admin-user`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --name
    required    string    body    Username of the administrator.The username:
    - Can include 1 to 32 characters.
    - Must start with a letter.
    - Can contain only letters, digits, and underscores (_).
  --password
    required    string    body    Password of the administrator. The password:
    - Can include 8 to 32 characters.
    - Must be a combination of uppercase letters, lowercase letters, digits, and the following special characters: ~!@#%^*-_=+? 
    Enter a strong password to improve security, preventing security risks such as brute force cracking.
```

## Examples

```bash
hcloud DDM ResetAdministrator --cli-profile=profileName --project_id=value --instance_id=value --name=value --password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
