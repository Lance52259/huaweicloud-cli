# ShowScript

Querying Script Information

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/scripts/{{script_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --script_name
    required    string    path    -
```

## Examples

```bash
hcloud DLF ShowScript --cli-profile=profileName --project_id=value --script_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    -
  type
    string    Script type
  directory
    string    Directory associated with the script
  content
    string    Script content
  connectionName
    string    Name of the connection associated with the script
  database
    string    Database where the script is executed
  queueName
    string    Name of the DLI queue associated with the script
  configuration
    string    Script parameters
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
