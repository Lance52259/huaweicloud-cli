# CreateDdmDatabase

This API is used to query schemas of a DDM instance

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --dn_instances.[N].id
    required    string    body    ID of the data node instance associated with the schema.
  --dn_instances.[N].user_name
    required    string    body    Username for logging in to the associated data node instance.
  --dn_instances.[N].user_password
    required    string    body    Password for logging in to the associated data node instance.
  --name
    required    string    body    Schema name, which:
    
    - Can include 2 to 48 characters.
    - Must start with a letter. 
    - Contains only lowercase letters, digits, and underscores (_).
    - Cannot contain keywords:
     "information_schema", "mysql", "performance_schema", "sys".
  --shard_mode
    required    string    body    Sharding mode of the schema. The value can be: 
    - cluster: indicates that the schema is in sharded mode.
    - single: indicates that the schema is in unsharded mode.
  --shard_number
    required    integer    body    Number of shards in the same working mode.
    - If shard_unit is not empty, the value is the product of the shard_unit value and the associated RDS instances.
    - If shard_unit is left blank, the value must be greater than the number of associated RDS instances and less than or equal to the product of the associated RDS instances and 64.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDM CreateDdmDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateDdmDatabase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dn_instances": [
      {
        "id": "string",
        "user_name": "string",
        "user_password": "string"
      }
    ],
    "name": "string",
    "shard_mode": "string",
    "shard_number": 0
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
hcloud DDM CreateDdmDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    ID of the job for deleting a schema
  name
    string    Schema name
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "0e20f87b-cb3a-4612-a2ae-16e3f04e1f4c",
  "name": "mytestdb"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
