# BatchValidateClustersConnections

- This API is used to test connections in cluster mode.
- This API is used to test connections for a primary/standby task.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/cluster/batch-connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].action
    required    string    body    Specific operation to be performed.
  --jobs.[N].job_id
    required    string    body    Task ID. (In cluster mode, the value is the ID of the parent task.)
  --jobs.[N].property
    required    string    body    Operation parameters (API Reference - Testing Connections in Batches (Cluster Mode) - Property Field Data Structure Description) [Field Description Reference](https://support.huaweicloud.com/intl/en-us/api-drs/drs_03_0106.html)
    Database type. Values: **mysql**, **taurusha**, **sqlserver**, **postgresql**, **ddm**, **mongodb**, **awsdocumentdb**, **hwmongodb**, **hwpostgresql**, **oracle**, **taurus**, **gaussdb**, **kafka**, **mrsKafka**, **cassandra**, **dynamo**, **dws**, **gaussdbv5**, **gaussdbv5ha**, **gaussmongodb**, **multigaussdbv5**, **dmq**, **gaussdbt**, **gaussdbtha**, **gaussdb300**, **elasticsearch**, **db2**, **tidb**, **redis**, **gaussredis**, **rediscluster**, **mariadb**, **oceanbase**, **informix**, **gaussdbv1**, **gausscassandra**, **geminidynamo**, **dds**, **tauruslite**, **star-rocks**, **gaussdbformysqllite**, **taurus-postgresql**, **thl**, **opengauss**, **ddmforgaussdb**, and **gaussdbmultimaster**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchValidateClustersConnections/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchValidateClustersConnections/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "action": "testConnection",
        "job_id": "string",
        "property": "[{\"dbtype\":\"mongodb\",\"dbport\":0,\"ssllink\":false,\"nettype\":\"eip\",\"endpointtype\":\"so\",\"ip\":\"192.168.7.217:8635\",\"dbName\":\"admin\",\"dbuser\":\"rwuser\",\"dbpassword\":\"******\"},{\"dbtype\":\"mongodb\",\"dbport\":0,\"ssllink\":false,\"nettype\":\"eip\",\"endpointtype\":\"so\",\"ip\":\"192.168.7.72:8635\",\"dbName\":\"admin\",\"dbuser\":\"rwuser\",\"dbpassword\":\"******\"},{\"ip\":\"192.168.7.37:8635\",\"nettype\":\"eip\",\"dbtype\":\"mongodb\",\"dbport\":0,\"dbuser\":\"rwuser\",\"dbpassword\":\"******\",\"ssllink\":false,\"sslcertkey\":\"\",\"sslcertname\":\"\",\"sslcertchecksum\":\"\",\"endpointtype\":\"ls\",\"dbName\":\"admin\"}]"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchValidateClustersConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Test result.
    - true: success
    - false: failure
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  results.[N].success
    boolean    Whether the operation succeeded.
  count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "id": "0eb704d0-5a1c-4cbd-b675-91152f06jb11",
      "status": "true"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
