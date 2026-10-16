# ListScripts

Querying the List of Scripts

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/scripts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLF ListScripts --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    -
  scripts.[N].name
    string    -
  scripts.[N].type
    string    Script type
  scripts.[N].directory
    string    Directory associated with the script
  scripts.[N].content
    string    Script content
  scripts.[N].connectionName
    string    Name of the connection associated with the script
  scripts.[N].database
    string    Database where the script is executed
  scripts.[N].queueName
    string    Name of the DLI queue associated with the script
  scripts.[N].configuration
    string    Script parameters
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
