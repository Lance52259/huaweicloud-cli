# CreateConfiguration

This API is used to create a parameter template and configure the name, description, DB engine, and parameter values in the parameter template.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL CreateConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore": {
      "mode": "string",
      "type": "string",
      "version": "string"
    },
    "description": "string",
    "instance_id": "string",
    "name": "string",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforNoSQL CreateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration.created
    string    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  configuration.datastore_name
    string    Database name
  configuration.datastore_version_name
    string    DB version name
  configuration.description
    string    Parameter template description.
  configuration.id
    string    Parameter Template ID.
  configuration.mode
    string    DB instance type.
    - ReplicaSet: GeminiDB Mongo instances in a replica set
    - InfluxdbSingle: single-node GeminiDB Influx instance
    - CloudNativeCluster: GeminiDB Cassandra instance with cloud native storage
  configuration.name
    string    Parameter template name
  configuration.updated
    string    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
```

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
