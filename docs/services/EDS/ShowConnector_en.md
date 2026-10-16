# ShowConnector

Query the connector details of the specified tenant

- Service: EDS (EDS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Connector id, specifies the id of the connector under the data exchange space
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
```

## Examples

```bash
hcloud EDS ShowConnector --cli-profile=profileName --project_id=value --connector_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connector_id
    string    Connector id
  connector_name
    string    Connector name.
  connector_description
    string    Connector description
  create_time
    string    Connector creation time
  connector_url
    string    Connector access Address
  result_code
    string    Connector operation result return code
  result_description
    string    Connector operation result description
  connector_status
    string    Current status of the connector
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connector_description": "string",
  "connector_id": "string",
  "connector_name": "string",
  "connector_status": "ACTIVE",
  "connector_url": "string",
  "create_time": "string",
  "result_code": "string",
  "result_description": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
