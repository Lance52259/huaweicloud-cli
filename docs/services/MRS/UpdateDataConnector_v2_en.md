# UpdateDataConnector

This API is used to update a data connection.

- Service: MRS (MRS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/data-connectors/{{connector_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Data connection ID
  --data_connector.connector_name
    required    string    body    Data connection name
  --data_connector.source_info
    required    string    body    Data source information, in JSON format. The content varies from one data connection to another. For details about the **source_info** content for each data source, see the example request.
  --data_connector.source_type
    required    string    body    Data connection type.
    - RDS_POSTGRES：RDS PostgreSQL database
    - RDS_MYSQL：RDS MySQL database
    - gaussdb-mysql：GaussDB(for MySQL)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS UpdateDataConnector/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateDataConnector/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_connector": {
      "connector_name": "string",
      "source_info": "{\"db_name\":\"default\",\"user_name\":\"mrs\",\"password\":\"******\",\"rds_instance_id\":\"3aa55f1cb4c3491686936130f21e9f16in01\"}",
      "source_type": "RDS_MYSQL"
    }
  },
  "path": {
    "connector_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS UpdateDataConnector/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result of the mapping update request. Value **succeeded** indicates that the operation is successful, and value **failed** indicates that the operation fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
