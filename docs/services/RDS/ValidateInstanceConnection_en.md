# ValidateInstanceConnection

This API is used to test connectivity between one RDS for SQL Server instance and another RDS for SQL Server instance or a remote SQL Server database.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/replication/login-test`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ValidateInstanceConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ValidateInstanceConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "target_instance_id": "1aa833000a124455a6801e83cca37e6ein04",
    "user_info": {
      "login_user_name": "rdsuser",
      "login_user_password": "password",
      "server_ip": "192.168.0.1",
      "server_port": "1433"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ValidateInstanceConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
