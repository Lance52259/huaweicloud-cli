# CancelContract

Terminate the contract

- Service: EDS (EDS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/contracts/{{contract_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Connector id, specifies the id of the connector under the data exchange space
  --contract_id
    required    string    path    Contract id, which is used to terminate a contract.
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
```

## Examples

```bash
hcloud EDS CancelContract --cli-profile=profileName --project_id=value --connector_id=value --contract_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  contract_id
    string    Contract id
  contract_name
    string    Contract name
  result_code
    string    Contract operation result code
  result_description
    string    Contract operation result description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "contract_id": "string",
  "contract_name": "string",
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
