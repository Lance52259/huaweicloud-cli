# CreateDatabase

This API is used to create a database in a specified DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST 01 /v3/{{project_id}}/instances/{{instance_id}}/database`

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
  --character_set
    required    string    body    Character set used by the database, such as utf8, gbk, and ascii.
  --name
    required    string    body    Database name
     The database name can contain 1 to 64 characters. Only letters, digits, hyphens (-), underscores (_), and dollar signs ($) are allowed. The total number of dollar signs ($) cannot exceed 10. MySQL 8.0 does not support dollar signs ($).
  --comment
    optional    string    body    Database remarks. The value contains a maximum of 512 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "character_set": "value",
    "comment": "value",
    "name": "value"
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
hcloud RDS CreateDatabase --cli-profile=profileName --cli-jsonInput=request.json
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
