# ModifyResourceConfig

Modify configuration information about the application resource.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v3.0/applications/resource-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --cmdb_url
    required    string    body    Indicates the CMDB URL.
  --extend_params
    required    string    body    Indicates the extended information.
  --order
    required    integer    body    Indicates the tab sequence. The default value is 0.
  --params
    required    string    body    Indicates the configuration information.
  --resource_type
    required    string    body    Indicates the resource type(The type of resources the user wants to add to the application, like CLOUD_VOLUME).
  --show
    required    boolean    body    Indicates whether to display the tabs.
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyResourceConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyResourceConfig --skeleton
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
hcloud ManageOneSCHCS ModifyResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
