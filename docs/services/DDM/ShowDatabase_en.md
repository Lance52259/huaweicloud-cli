# ShowDatabase

This API is used to query details about a specified schema.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}/databases/{{ddm_dbname}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ddm_dbname
    required    string    path    Name of the schema to be queried. The name is case-insensitive.
  --instance_id
    required    string    path    DDM instance ID.
```

## Examples

```bash
hcloud DDM ShowDatabase --cli-profile=profileName --project_id=value --ddm_dbname=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database": {
    "created": 1604631243234,
    "dataVips": [
      {
        "id": "192.168.185.97:5066"
      }
    ],
    "databases": [
      {
        "created": 1604631243234,
        "dbslot": 0,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0000",
        "name": "db_7567_0000",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 1,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0001",
        "name": "db_7567_0001",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 2,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0002",
        "name": "db_7567_0002",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 3,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0003",
        "name": "db_7567_0003",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 4,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0004",
        "name": "db_7567_0004",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 5,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0005",
        "name": "db_7567_0005",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 6,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0006",
        "name": "db_7567_0006",
        "status": "RUNNING",
        "updated": 1604631243234
      },
      {
        "created": 1604631243234,
        "dbslot": 7,
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "idName": "db_7567_0007",
        "name": "db_7567_0007",
        "status": "RUNNING",
        "updated": 1604631243234
      }
    ],
    "name": "db_7567",
    "shard_mode": "cluster",
    "shard_number": 8,
    "shard_unit": 8,
    "status": "RUNNING",
    "updated": 1604631243234,
    "used_rds": [
      {
        "id": "e70a82534a364492b795c5080e3a1591in01",
        "name": "rds-5338",
        "status": "normal"
      }
    ]
  }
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
