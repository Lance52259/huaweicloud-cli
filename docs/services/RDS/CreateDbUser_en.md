# CreateDbUser

This API is used to create a database account for a specified DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 01 /v3/{{project_id}}/instances/{{instance_id}}/db_user`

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
    required    string    body    Specifies the username of the database account.
    The username consists of 1 to 32 characters. Only lowercase letters, digits, hyphens (-), and underscores (_) are allowed.
    - If the database version is MySQL 5.6, the username consists of 1 to 16 characters.
    - If the database version is MySQL 5.7 or 8.0, the username consists of 1 to 32 characters.
  --password
    required    string    body    Specifies the password of the database account.
    
    Valid value:
    
    The parameter must be 8 to 32 characters long and contain only letters (case-sensitive), digits, and special characters (~!@#$%^*-_=+?,()&). The value must be different from name or name spelled backwards.
    
    You are advised to enter a strong password to improve security, preventing security risks such as brute force cracking.
  --comment
    optional    string    body    Remarks of the database account.
    The value can consist of 1 to 512 characters. Only MySQL 8.0.25 and later versions are supported.
  --databases.[N].name
    optional    string    body    Existing database name.
  --databases.[N].readonly
    optional    boolean    body    Whether the permission is read-only
  --hosts.[N]
    optional    array<string>    body    List of IP addresses for authorized users to log in to hosts.
    • To enable all IP addresses to access the DB instance, enter %.
    • To enable all IP addresses of 10.10.10.X to access the DB instance, enter 10.10.10.%.
    • Multiple IP addresses can be entered.
  --is_privilege
    optional    boolean    body    Whether to create privileged account.
    • The default value is false. Currently, the value true is not supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateDbUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateDbUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "comment": "value",
    "databases": [
      {
        "name": "value",
        "readonly": true
      }
    ],
    "hosts": [
      {}
    ],
    "is_privilege": true,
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
hcloud RDS CreateDbUser --cli-profile=profileName --cli-jsonInput=request.json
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
