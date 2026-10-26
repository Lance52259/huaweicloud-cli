# CreatePostgresqlDatabaseSchema

This API is used to create a database schema in a specified DB instance.


- Service: RDS (RDS)
- API Version: v3
- Request: `POST 02 /v3/{{project_id}}/instances/{{instance_id}}/schema`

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
  --db_name
    required    string    body    Database name
     
     The value can contain 1 to 63 characters, including letters, digits, and underscores (_). It cannot start with pg or a digit, and must be different from RDS for PostgreSQL template library names.
     
     RDS for PostgreSQL template libraries include postgres, template0, and template1.
  --schemas.[N].owner
    required    string    body    Database owner
     
     The value can contain 1 to 63 characters. It cannot start with pg or a digit, and must be different from system usernames.
     
     System users include **rdsAdmin**, **rdsMetric**, **rdsBackup**, **rdsRepl**, **rdsProxy**, and **rdsDdm**.
  --schemas.[N].schema_name
    required    string    body    Schema name
     
     The value can contain 1 to 63 characters, including letters, digits, and underscores (_). It cannot start with pg or a digit, and must be different from RDS for PostgreSQL template library names and existing schema names.
     RDS for PostgreSQL template libraries include postgres, template0, and template1.
     
     Existing schemas include public and information_schema.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreatePostgresqlDatabaseSchema --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreatePostgresqlDatabaseSchema --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_name": "value",
    "schemas": [
      {
        "owner": "value",
        "schema_name": "value"
      }
    ]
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
hcloud RDS CreatePostgresqlDatabaseSchema --cli-profile=profileName --cli-jsonInput=request.json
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
