# CreateConfiguration

This API is used to create a parameter template and configure the name, description, DB engine, and parameter values in the parameter template.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    **Explanation:**
    Parameter template name
    **Constraints:**
    The name can contain a maximum of 64 characters and can contain only uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), and periods (.).
    **Constraints:**
    N/A
    **Default value:**
    N/A
  --datastore.mode
    optional    string    body    **Explanation:**
    DB instance type
    **Constraints:**
    This parameter is mandatory when you create a GeminiDB Mongo or GeminiDB Cassandra instance with cloud native storage.
    **Values:**
    Database version
    - ReplicaSet, indicating that the instance is a GeminiDB Mongo replica set.
    - InfluxdbSingle, indicating that the instance is a single-node GeminiDB Influx instance.
    - EnhancedCluster: GeminiDB Influx instance in a performance-enhanced cluster
    - CloudNativeCluster: GeminiDB Influx instance with cloud native storage
    - CloudNativeCluster: GeminiDB Cassandra instance with cloud native storage
    - CloudNativeCluster: GeminiDB Redis instance with cloud native storage
    **Default value:**
    If this parameter is not transferred, the parameter template of a GeminiDB Cassandra instance with classic storage is queried by default.
  --datastore.type
    optional    string    body    **Explanation:**
    Database type
    **Constraints:**
    N/A
    **Values:**
    - cassandra: GeminiDB Cassandra instance
    - mongodb: GeminiDB Mongo instance
    - influxdb: GeminiDB Influx instance
    - redis: GeminiDB Redis instance
    - dynamodb: GeminiDB (DynamoDB API compatible) instance
    - hbase: GeminiDB HBase instance
    **Default value:**
    N/A
  --datastore.version
    optional    string    body    **Explanation:**
    Database version
    **Constraints:**
    N/A
    **Values:**
    Database version
    - 3.11: GeminiDB Cassandra instance 3.11
    - 4.0: GeminiDB Mongo instance 4.0
    - 1.8: GeminiDB Influx instance 1.8
    - 5.0: GeminiDB Redis instance 5.0
    **Default value:**
    N/A
  --description
    optional    string    body    **Explanation:**
    Parameter template description
    **Constraints:**
    The description can contain a maximum of 256 characters except the following special characters: >!<"&'=
    **Constraints:**
    N/A
    **Default value:**
    N/A
  --instance_id
    optional    string    body    **Explanation:**
    Instance ID, which can be obtained by following Querying Instances and Details. If no instance is available, call the API by flowing Creating an Instance to create one.
    If this parameter is specified, the parameter template will be created based on the instance information.
    **Constraints:**
    N/A
    **Constraints:**
    N/A
    **Default value:**
    N/A
  --values.{*}
    optional    string    body    **Explanation:**
    Parameter values defined by users based on a default parameter template
    **Constraints:**
    N/A
    **Constraints:**
    N/A
    **Default value:**
    Keep the parameter values unchanged by default.
```

## Examples

1. Run `hcloud GaussDBforNoSQL CreateConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "datastore": {
      "mode": "value",
      "type": "value",
      "version": "value"
    },
    "description": "value",
    "instance_id": "value",
    "name": "value",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CreateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration": {
    "created": "2017-04-09T08:27:56+0800",
    "datastore_name": "cassandra",
    "datastore_version_name": "3.11",
    "description": "configuration_test",
    "id": "463b4b58d0e84e2b95605dea4552fdpr06",
    "name": "configuration_test",
    "updated": "2017-04-09T08:27:56+0800"
  }
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
