# AddResourceConfig

Indicates the request body for adding configuration information about an application resource.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications/resource-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --order
    required    integer    body    Indicates the tab sequence. The default value is 0.
  --params
    required    string    body    Indicates the configuration information.
  --resource_type
    required    string    body    Indicates the resource type(The type of resources the user wants to add to the application, like CLOUD_VOLUME).
  --show
    required    boolean    body    Indicates whether to display the tabs.
  --cmdb_url
    optional    string    body    Indicates the CMDB URL.
  --extend_params
    optional    string    body    Indicates the extended information.
```

## Examples

1. Run `hcloud ManageOneSCHCS AddResourceConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS AddResourceConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cmdb_url": "value",
    "extend_params": "value",
    "order": 1,
    "params": "value",
    "resource_type": "value",
    "show": true
  }
}
```

```bash
hcloud ManageOneSCHCS AddResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_type": "CLOUD_ORACLE"
}
```

## Common Error Codes

No built-in error code data for this service.
