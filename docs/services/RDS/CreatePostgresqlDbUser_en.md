# CreatePostgresqlDbUser

This API is used to create a database account for a specified DB instance.


- Service: RDS (RDS)
- API Version: v3
- Request: `POST 02 /v3/{{project_id}}/instances/{{instance_id}}/db_user`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --name
    required    string    body    Username of the database account
     
     The value can contain 1 to 63 characters, including letters, digits, and underscores (_). It cannot start with pg or a digit and must be different from system usernames.
     
     System users include **rdsAdmin**, **rdsMetric**, **rdsBackup**, **rdsRepl**, **rdsProxy**, **rdsDdm**, and **rdsDisaster**.
  --password
    required    string    body    Password of the database account
     
     The value must be 8 to 32 characters long and contain at least three types of the following characters: uppercase letters, lowercase letters, digits, and special characters (~!@#%^*-_=+?,). The value must be different from **name** or **name** spelled backwards.
     
     Enter a strong password to improve security, preventing security risks such as brute force cracking.
  --comment
    optional    string    body    Remarks of the database account.
    The value can consist of 1 to 512 characters.
```

## Examples

1. Run `hcloud RDS CreatePostgresqlDbUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreatePostgresqlDbUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "comment": "value",
    "name": "value",
    "password": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS CreatePostgresqlDbUser --cli-profile=profileName --cli-jsonInput=request.json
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
