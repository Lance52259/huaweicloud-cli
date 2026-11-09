# ListConfigurationTemplates

This API is used to obtain parameter templates, including all of the default and custom parameter templates.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Upper limit of the number of queried records.
    - Range: 1 to 100
    - If this parameter is not transferred, the first 100 records are queried by default.
  --offset
    optional    integer    query    Index offset
      - If offset is set to N, the resource query starts from the N+1 piece of data. The default value is 0, indicating that the query starts from the first piece of data.
      - The value must be a positive integer.
```

## Examples

```bash
hcloud GaussDBforNoSQL ListConfigurationTemplates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configurations.[N].created
    string    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  configurations.[N].datastore_name
    string    Database name
  configurations.[N].datastore_version_name
    string    DB version name
  configurations.[N].description
    string    Parameter template description.
  configurations.[N].id
    string    Parameter Template ID.
  configurations.[N].mode
    string    DB instance type
    GeminiDB Cassandra Cluster type is "Cluster"
    GeminiDB Mongo ReplicaSet type is "ReplicaSet"
    GeminiDB Mongo Sharding type is "Sharding"
    GeminiDB Influx Cluster type is "Cluster"
    GeminiDB Influx InfluxdbSingle type is "InfluxdbSingle"
    GeminiDB Redis Cluster type is "Cluster"
    GeminiDB Redis Replication type is "Replication"
  configurations.[N].name
    string    Parameter template name
  configurations.[N].updated
    string    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
  configurations.[N].user_defined
    boolean    Whether the parameter template is a custom template.
    - false: The parameter template is a default parameter template.
    - true: The parameter template is a custom template.
  count
    integer    Total number of records
  quota
    integer    The maximum number of custom parameter templates that a user can create
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2019-05-15T11:53:34+0000",
      "datastore_name": "cassandra",
      "datastore_version_name": "3.11",
      "description": "configuration_test",
      "id": "887ea0d1bb0843c49e8d8e5a09a95652pr06",
      "mode": "Cluster",
      "name": "configuration_test",
      "updated": "2019-05-15T11:53:34+0000",
      "user_defined": true
    },
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "cassandra",
      "datastore_version_name": "3.11",
      "description": "Default parameter group for cassandra 3.11",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr06",
      "mode": "Cluster",
      "name": "Default-Cassandra-3.11",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "count": 2,
  "quota": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
