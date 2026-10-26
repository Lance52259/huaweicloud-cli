# ExportTerminalsBindingDesktopsInfoNew

Exports information about terminal-desktop binding to an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/{{project_id}}/terminals/binding-desktops/template/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --language
    required    string    query    Language.
    
    - **zh_CN**: Chinese
    - **en_US**: English
  --computer_name
    optional    string    query    Desktop name.
  --mac
    optional    string    query    MAC address.
```

## Examples

```bash
hcloud Workspace ExportTerminalsBindingDesktopsInfoNew --cli-profile=profileName --project_id=value --language=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
