# ShowIpNumRequirement

This API is used to query IP addresses required for creating an instance or adding nodes to an instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/ip-num-requirement`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_num
    required    integer    query    Number of nodes required for creating an instance or adding nodes. The maximum value is 200.
  --engine_name
    optional    string    query    Database engine name. If no instance ID is transferred, this parameter is mandatory.
      - cassandra: GeminiDB Cassandra
      - mongodb: GeminiDB Mongo
      - influxdb: GeminiDB Influx
      - redis: GeminiDB Redis
  --instance_id
    optional    string    query    Instance ID.
  --instance_mode
    optional    string    query    Instance type. If no instance ID is transferred, this parameter is mandatory.
      - Cluster: GeminiDB Cassandra, GeminiDB Influx, and GeminiDB Redis Proxy cluster instance type in classic deployment mode.
      - CloudNativeCluster: GeminiDB Cassandra, GeminiDB Influx, and GeminiDB Redis cluster instance type in cloud native deployment mode.
      - RedisCluster: GeminiDB Redis Cluster cluster instance type in classic deployment mode.
      - Replication: GeminiDB Redis primary/standby instance type in classic deployment mode.
      - InfluxdbSingle: GeminiDB Influx single-node instance type in classic deployment mode.
      - ReplicaSet: GeminiDB Mongo replica set instance type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShowIpNumRequirement --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowIpNumRequirement --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_name": "value",
    "instance_id": "value",
    "instance_mode": "value",
    "node_num": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL ShowIpNumRequirement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
