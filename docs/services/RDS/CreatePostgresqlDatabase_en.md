# CreatePostgresqlDatabase

This API is used to create a database in a specified DB instance.


- Service: RDS (RDS)
- API Version: v3
- Request: `POST 02 /v3/{{project_id}}/instances/{{instance_id}}/database`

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
    required    string    body    Database name
     
     The value can contain 1 to 63 characters, including letters, digits, and underscores (_). It cannot start with pg or a digit, and must be different from RDS for PostgreSQL template library names.
     
     RDS for PostgreSQL template libraries include postgres, template0, and template1.
  --character_set
    optional    string    body    Database character set. The default value is **UTF8**.
  --comment
    optional    string    body    Database remarks
  --is_revoke_public_privilege
    optional    boolean    body    Whether to reclaim the PUBLIC CREATE permission for the public schema.
    true,Indicates that the permission is recycled.
    false,Indicates that the permission is not recycled.
    Default is false.
  --lc_collate
    optional    string    body    Database collocation. The default value is **en_US.UTF-8**.
     
     - Notice:
     For different collation rules, the execution result of a statement may be different.
     For example, the execution result of **select 'a'>'A';** is **false** when this parameter is set to **en_US.utf8** and is **true** when this parameter is set to **'C'**. If a database is migrated from "O" to PostgreSQL, this parameter needs to be set to **'C'** to meet your expectations. You can query the supported collation rules from the pg_collation table.
  --lc_ctype
    optional    string    body    Database classification. The default value is **en_US.UTF-8**.
  --owner
    optional    string    body    Database user. The default value is **root**. The value must be an existing username and must be different from system usernames.
     
     System users include **rdsAdmin**, **rdsMetric**, **rdsBackup**, **rdsRepl**, **rdsProxy**, and **rdsDdm**.
  --template
    optional    string    body    Name of the database template. The value can be **template0** or **template1** (default value).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreatePostgresqlDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreatePostgresqlDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "character_set": "value",
    "comment": "value",
    "is_revoke_public_privilege": true,
    "lc_collate": "value",
    "lc_ctype": "value",
    "name": "value",
    "owner": "value",
    "template": "value"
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
hcloud RDS CreatePostgresqlDatabase --cli-profile=profileName --cli-jsonInput=request.json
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
