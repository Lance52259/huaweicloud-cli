# ListsAgencyPermissions

This API is used to obtain the permissions required by the agency based on the source database type, destination database type, and whether the database is self-managed.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/agency/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListsAgencyPermissions/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListsAgencyPermissions/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListsAgencyPermissions/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
