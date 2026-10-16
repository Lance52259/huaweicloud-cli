# AddConnectorUser

Assigning a subaccount

- Service: EDS (EDS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/users`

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
  --role_list.[N]
    required    array<string>    body    Role list
  --user_name
    required    string    body    User name
```

## Examples

1. Run `hcloud EDS AddConnectorUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EDS AddConnectorUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "role_list": [
      {}
    ],
    "user_name": "value"
  },
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud EDS AddConnectorUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user_name
    string    User name
  result_code
    string    Return code of the user operation result.
  result_description
    string    User operation result description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result_code": "string",
  "result_description": "string",
  "user_name": "string"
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
