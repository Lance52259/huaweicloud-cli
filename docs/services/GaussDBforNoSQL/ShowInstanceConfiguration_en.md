# ShowInstanceConfiguration

This API is used to obtain information about parameters of a specified instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowInstanceConfiguration --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration_parameters.[N].description
    string    Parameter description
  configuration_parameters.[N].name
    string    Parameter name
  configuration_parameters.[N].readonly
    boolean    Whether the parameter is read-only.
    - If the value is false, the parameter is not read-only.
    - If the value is true, the parameter is read-only.
  configuration_parameters.[N].restart_required
    boolean    Whether the instance needs to be restarted.
    - If the value is false, restart is not required.
    - If the value is true, restart is required.
  configuration_parameters.[N].type
    string    Parameter type. The value can be string, integer, boolean, list, or float.
  configuration_parameters.[N].value
    string    Parameter value
  configuration_parameters.[N].value_range
    string    Value range. For example, the value of the Integer type ranges from 0 to 1, and the value of the Boolean type is true or false.
  created
    string    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  datastore_name
    string    Database name.
  datastore_version_name
    string    Database version.
  id
    string    param group template id
  mode
    string    DB instance type
    GeminiDB Cassandra Cluster type is "Cluster"
    GeminiDB Mongo ReplicaSet type is "ReplicaSet"
    GeminiDB Mongo Sharding type is "Sharding"
    GeminiDB Influx Cluster type is "Cluster"
    GeminiDB Influx InfluxdbSingle type is "InfluxdbSingle"
    GeminiDB Redis Cluster type is "Cluster"
    GeminiDB Redis Replication type is "Replication"
  updated
    string    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_parameters": [
    {
      "description": "Number of concurrent read threads.",
      "name": "concurrent_reads",
      "readonly": true,
      "restart_required": true,
      "type": "integer",
      "value": "64",
      "value_range": "4-512"
    }
  ],
  "created": "2018-10-11 11:40:44",
  "datastore_name": "cassandra",
  "datastore_version_name": "3.11",
  "id": "9ad6bc82146e4043a50c963ab3bf09adpr06",
  "mode": "Cluster",
  "updated": "2018-10-11 11:40:44"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
