# CreateDataConnector

This API is used to create data connections.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/data-connectors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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

```bash
hcloud MRS CreateDataConnector/v2 --cli-profile=profileName --project_id=value --data_connector.connector_name=value --data_connector.source_info=value --data_connector.source_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  connector_id
    string    Data connection ID returned by the system after a data connection is created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
"{\n    \"connector_id\":\"0822239c1e80d4502f82c008937da9b5\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
