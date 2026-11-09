# ListConfigurationDatastores

This API is used to query API that support parameter templates.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/datastores`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListConfigurationDatastores --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datastores.[N].datastore_name
    string    **Definition**
    Database API
    **Range**
    - cassandra: GeminiDB Cassandra instance
    - mongodb: GeminiDB Mongo instance
    - influxdb: GeminiDB Influx instance
    - redis: GeminiDB Redis instance
    - dynamodb: GeminiDB DynamoDB-Compatible instance
    - hbase: GeminiDB HBase instance
  datastores.[N].mode
    string    **Definition**
    Instance type
    **Range**
    - Cluster: GeminiDB Cassandra cluster instance with classic storage
    - CloudNativeCluster: GeminiDB Cassandra cluster instance with cloud native storage
    - ReplicaSet: GeminiDB Mongo instance 4.0 in a replica set
    - Cluster: GeminiDB Influx cluster instance which classic storage
    - CloudNativeCluster: GeminiDB Influx cluster (performance-enhanced) instance with cloud native storage
    - EnhancedCluster: GeminiDB Influx cluster (performance-enhanced) instance with classic storage
    - InfluxdbSingle: single-node GeminiDB Influx instance
    - Cluster: proxy cluster GeminiDB Redis instance which classic storage
    - CloudNativeCluster: GeminiDB Redis cluster instance with cloud native storage
    - RedisCluster: Redis Cluster GeminiDB Redis instance which classic storage. For more information about the Redis Cluster GeminiDB Redis instance, see "Creating an Instance".
    - Replication: primary/standby GeminiDB Redis instance with classic storage
  datastores.[N].version
    string    **Definition**
    Database API version
    **Range**
    - 3.11: GeminiDB Cassandra instance 3.11
    - 4.0: GeminiDB Mongo instance 4.0
    - 1.8: GeminiDB Influx instance 1.8
    - 5.0: GeminiDB Redis instance 5.0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastores": [
    {
      "datastore_name": "mongodb",
      "mode": "ReplicaSet",
      "version": "4.0"
    },
    {
      "datastore_name": "influxdb",
      "mode": "InfluxdbCluster",
      "version": "1.8"
    },
    {
      "datastore_name": "cassandra",
      "mode": "ReplicaCircle",
      "version": "3.11"
    },
    {
      "datastore_name": "redis",
      "mode": "RedisCluster",
      "version": "5.0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
