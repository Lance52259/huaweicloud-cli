# ValidateInstanceConnection

This API is used to test connectivity between one RDS for SQL Server instance and another RDS for SQL Server instance or a remote SQL Server database.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/replication/login-test`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance Id.
  --target_instance_id
    optional    string    body    Target instance ID.
  --user_info.login_user_name
    optional    string    body    Login name.
  --user_info.login_user_password
    optional    string    body    Login password.
  --user_info.server_ip
    optional    string    body    Server IP address.
  --user_info.server_port
    optional    integer    body    Port number.
```

## Examples

1. Run `hcloud RDS ValidateInstanceConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ValidateInstanceConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "target_instance_id": "value",
    "user_info": {
      "login_user_name": "value",
      "login_user_password": "value",
      "server_ip": "value",
      "server_port": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ValidateInstanceConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resp": "successful"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
