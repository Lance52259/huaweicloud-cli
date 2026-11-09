# ListDataConnector

This API is used to query a data connection list.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/data-connectors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --available
    optional    boolean    query    Whether the data connection is available
  --connector_id
    optional    string    query    Data connection ID
  --connector_name
    optional    string    query    Data connection name
  --limit
    optional    integer    query    Number of returned resources on each page
  --offset
    optional    integer    query    Start offset of the pagination query
  --source_type
    optional    string    query    Data source type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ListDataConnector/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ListDataConnector/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "available": true,
    "connector_id": "value",
    "connector_name": "value",
    "limit": 1,
    "offset": 1,
    "source_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ListDataConnector/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_connectors.[N]
    array<string>    Data connection details
  total_count
    integer    Number of data connections
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_connectors": [
    {
      "connector_id": "7d169c6c-ab50-4a56-a5d2-240ca20aabda",
      "connector_name": "test",
      "create_by": "148c89d603e048b291f5940935b38f46",
      "create_time": 1681270961,
      "create_user": "xxx",
      "encrypt_type": 2,
      "last_update_by": "148c89d603e048b291f5940935b38f46",
      "last_update_time": 1681270961,
      "source_info": "{\"rds_instance_id\":\"3ce1ae8af8cd43b2bcbd18b7541bb8b0in01\",\"jdbc_url\":\"jdbc:mysql://192.XXX.XXX.XXX:3306/test?socketTimeout=60000\",\"db_name\":\"test\",\"user_name\":\"root\",\"driver_path\":\"mrs-public/dirvers/mysql-connector-java-5.1.47.jar\"}",
      "source_type": "RDS_MYSQL",
      "status": 0,
      "tenant_id": "xxxxe662a7e24cc99bfc858c4558dbf6"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
