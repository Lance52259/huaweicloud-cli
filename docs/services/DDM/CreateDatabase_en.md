# CreateDatabase

This API is used to query schemas of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --databases.[N].name
    required    string    body    Schema name, which:
    
    - Can include 2 to 48 characters.
    - Must start with a letter. 
    - Contains only lowercase letters, digits, and underscores (_).
    - Cannot contain keywords:
     "information_schema", "mysql", "performance_schema", "sys".
  --databases.[N].shard_mode
    required    string    body    Sharding mode of the schema. The value can be: 
    - cluster: indicates that the schema is in sharded mode.
    - single: indicates that the schema is in unsharded mode.
  --databases.[N].shard_number
    required    integer    body    Number of shards in the same working mode.
    - If shard_unit is not empty, the value is the product of the shard_unit value and the associated RDS instances.
    - If shard_unit is left blank, the value must be greater than the number of associated RDS instances and less than or equal to the product of the associated RDS instances and 64.
  --databases.[N].used_rds.[N].adminPassword
    required    string    body    Password for logging in to the associated RDS instance.
  --databases.[N].used_rds.[N].adminUser
    required    string    body    Account for logging in to the RDS instance that will be associated with the schema.
  --databases.[N].used_rds.[N].id
    required    string    body    ID of the RDS instance associated with the schema
  --databases.[N].shard_unit
    optional    integer    body    Number of shards per RDS instance This parameter is optional.
    
    - The value is 1 if the schema is unsharded.
    - The value ranges from 1 to 64 if the schema is sharded.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM CreateDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "databases": [
      {
        "name": "mytestdb",
        "shard_mode": "cluster",
        "shard_number": 8,
        "shard_unit": 8,
        "used_rds": [
          {
            "adminPassword": "PassWord_234",
            "adminUser": "root",
            "id": "f296c394f13f48449d715bf99af07e59in01"
          }
        ]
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
hcloud DDM CreateDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N].name
    string    Schema name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "name": "mytestdb"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
