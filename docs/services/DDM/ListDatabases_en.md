# ListDatabases

This API is used to query schemas of a DDM instance.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 128.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListDatabases --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N].created
    integer    Time when the schema is created.
  databases.[N].name
    string    Schema name.
  databases.[N].shard_mode
    string    Sharding mode of the schema. The value can be: 
    
    - cluster: indicates that the schema is in sharded mode.
    - single: indicates that the schema is in unsharded mode.
  databases.[N].shard_number
    integer    Number of shards in the same working mode.
  databases.[N].shard_unit
    integer    Number of shards per RDS instance This parameter is optional.
  databases.[N].status
    string    Schema status.
  databases.[N].used_rds.[N].error_msg
    string    Response message. This parameter is not returned if no abnormality occurs.
  databases.[N].used_rds.[N].id
    string    Node ID of the associated RDS instance
  databases.[N].used_rds.[N].name
    string    Name of the associated RDS instance.
  databases.[N].used_rds.[N].status
    string    Status of the associated RDS instance.
  total
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "created": 1642063713625,
      "name": "mytestdb170",
      "shard_mode": "cluster",
      "shard_number": 8,
      "shard_unit": 8,
      "status": "RUNNING",
      "used_rds": [
        {
          "id": "c6f68fed9e74478c8679479a07d7d568in01",
          "name": "rds-test",
          "status": "normal"
        }
      ]
    }
  ],
  "total": 172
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
