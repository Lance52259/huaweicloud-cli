# ListsAgencyPermissions

This API is used to obtain the permissions required by the agency based on the source database type, destination database type, and whether the database is self-managed.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/agency/permissions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --is_non_dbs
    required    boolean    query    Indicates whether the database is self-managed.
  --source_type
    optional    string    query    Source database type.
    - mysql
    - sqlserver
    - postgresql
    - hwsql
    - mongodb
    - dws
    - oracle
    - taurus
    - tauruslite
    - ddm
    - kafka
    - mrsKafka
    - gaussdb
    - gaussdbv5
    - gaussdbv5ha
    - gaussmongodb
    - cassandra
    - dmq
    - gaussdbt
    - gaussdb300
    - gaussdbtha
    - elasticsearch
    - db2
    - tidb
    - redis
    - rediscluster
    - gaussredis
    - mariadb
    - gaussdbv1
    - informix
    - dynamo
    - gausscassandra
    - oceanbase
  --target_type
    optional    string    query    Destination database type.
    - mysql
    - sqlserver
    - postgresql
    - hwsql
    - mongodb
    - dws
    - oracle
    - taurus
    - tauruslite
    - ddm
    - kafka
    - mrsKafka
    - gaussdb
    - gaussdbv5
    - gaussdbv5ha
    - gaussmongodb
    - cassandra
    - dmq
    - gaussdbt
    - gaussdb300
    - gaussdbtha
    - elasticsearch
    - db2
    - tidb
    - redis
    - rediscluster
    - gaussredis
    - mariadb
    - gaussdbv1
    - informix
    - dynamo
    - gausscassandra
    - oceanbase
```

## Examples

1. Run `hcloud DRS ListsAgencyPermissions/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListsAgencyPermissions/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_non_dbs": true,
    "source_type": "value",
    "target_type": "value"
  }
}
```

```bash
hcloud DRS ListsAgencyPermissions/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  common_permissions.[N]
    array<string>    - DRS FullAccess: All permissions for DRS.
  engine_permissions.[N]
    array<string>    -  GaussDB ReadOnlyAccess: Read-only permissions for GaussDB.
    -  GeminiDB ReadOnlyAccess: Read-only permissions for GeminiDB, which is a distributed, multi-model NoSQL database service.
    -  GaussDBforMSQLReadOnlyAccess: Read-only permissions for GaussDB(for MySQL).
    -  DWS ReadOnlyAccess: Read-only permissions for GaussDB(DWS).
    -  DDM ReadOnlyAccess: Read-only permissions for DDM.
    -  DDS ReadOnlyPolicy: Read-only permissions for DDS.
    -  RDS ReadOnlyAccess: Read-only permissions for RDS.
    -  MRS ReadOnlyAccess: Read-only permissions for MRS, including permissions for querying clusters and read-only permissions for ECS, BMS, EVS, and VPC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n\"common_permissions\": [\n    \"DRS FullAccess\",\n  ],\n  \"engine_permissions\": [\n    \"RDS ReadOnlyAccess\",\n    \"GaussDBforMSQLReadOnlyAccess\"\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
