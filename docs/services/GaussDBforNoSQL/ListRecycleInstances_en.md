# ListRecycleInstances

This API is used to query all instances in the recycle bin.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/recycle-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–100
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Index offset
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    The value must be greater than or equal to 0.
    **Range**
    N/A
    **Default Value**
    0: The query starts from the first piece of data.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].backup_id
    string    **Definition**
    Backup ID
    **Range**
    N/A
  instances.[N].charge_type
    string    **Definition**
    Billing mode
    **Range**
    - **prePaid**：yearly/monthly
    - **postPaid**：indicates that the billing mode is pay-per-use.
  instances.[N].created_at
    string    **Definition**
    Instance creation time
    **Range**
    N/A
  instances.[N].data_store.type
    string    **Definition**
    Database type
    **Range**
    - cassandra: GeminiDB Cassandra instance
    - mongodb: GeminiDB Mongo instance
    - influxdb: GeminiDB Influx instance
    - redis: GeminiDB Redis instance
  instances.[N].data_store.version
    string    **Definition**
    Database version
    **Range**
    N/A
  instances.[N].deleted_at
    string    **Definition**
    Instance deletion time
    **Range**
    N/A
  instances.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID. 0 indicates that the default enterprise project is used.
    **Range**
    N/A
  instances.[N].id
    string    **Definition**
    Instance ID
    **Range**
    N/A
  instances.[N].mode
    string    **Definition**
     Instance type
     **Range**
     - **Cluster**: proxy cluster GeminiDB Cassandra, GeminiDB Influx, or GeminiDB Redis instance
     - **CloudNativeCluster**: GeminiDB Cassandra, Influx, or Redis cluster instance with cloud native storage
     - **RedisCluster**: Redis Cluster GeminiDB Redis instance with classic storage
     - **Replication**: primary/standby GeminiDB Redis instance with classic storage
     - **InfluxdbSingle**: single-node GeminiDB Influx instance with classic storage
     - **ReplicaSet**: GeminiDB Mongo instance in a replica set
  instances.[N].name
    string    **Definition**
    Instance name
    **Range**
    N/A
  instances.[N].product_type
    string    **Definition**
    Product type
    **Range**
    This parameter is used for GeminiDB Redis instances with cloud native storage. The value can be:
      -  Standard
      -  Capacity
  instances.[N].retained_until
    string    **Definition**
    Retention end time
    **Range**
    N/A
  total_count
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_id": "bf9ee62a7f7044c583c6765c916c36edbr02",
      "charge_mode": "postPaid",
      "created_at": "2022-01-01T10:00:00",
      "datastore": {
        "type": "cassandra",
        "version": "3.11"
      },
      "deleted_at": "2022-02-01T11:00:00",
      "enterprise_project_id": "0",
      "id": "07fc12a8e0e94df7a3fcf53d0b5e1605in02",
      "mode": "Cluster",
      "name": "test",
      "retained_until": "2022-02-02T11:00:00"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
