# CreateDdmDatabase

This API is used to query schemas of a DDM instance

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DDM CreateDdmDatabase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateDdmDatabase --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dn_instances": [
      {
        "id": "value",
        "user_name": "value",
        "user_password": "value"
      }
    ],
    "name": "value",
    "shard_mode": "value",
    "shard_number": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateDdmDatabase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
