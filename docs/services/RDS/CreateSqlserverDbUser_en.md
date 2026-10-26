# CreateSqlserverDbUser

This API is used to create a database account.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 03 /v3/{{project_id}}/instances/{{instance_id}}/db_user`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --name
    required    string    body    Username of the database account
     
     It can contain up to 128 characters and must be different from system usernames.
     
     System users include **rdsadmin**, **rdsuser**, **rdsbackup**, and **rdsmirror**.
  --password
    required    string    body    Password of the database account
     
     It consists of 8 to 128 characters and contains at least three types of the following characters: uppercase letters, lowercase letters, digits, and special characters.
     
     Enter a strong password to improve security, preventing security risks such as brute force cracking.
  --instance_readonly
    optional    boolean    body    Whether to create an instance-level read-only account.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateSqlserverDbUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateSqlserverDbUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_readonly": true,
    "name": "value",
    "password": "value"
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
hcloud RDS CreateSqlserverDbUser --cli-profile=profileName --cli-jsonInput=request.json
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
