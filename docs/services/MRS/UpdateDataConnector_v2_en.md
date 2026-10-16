# UpdateDataConnector

This API is used to update a data connection.

- Service: MRS (MRS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/data-connectors/{{connector_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud MRS UpdateDataConnector/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateDataConnector/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data_connector": {
      "connector_name": "value",
      "source_info": "value",
      "source_type": "value"
    }
  },
  "path": {
    "connector_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS UpdateDataConnector/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
