# ShowPluginInputs

Show Plugin Inputs

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/agent-plugin/plugin-input`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --[N].display_name
    required    string    body    **Definition:**
    Display name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --[N].plugin_attribution
    required    string    body    **Definition:**
    Extension attribute.
    **Constraints**:
    N/A
    **Value range**:
    - **custom**: custom extension.
    - **official**: official extension.
    **Default value**:
    N/A
  --[N].plugin_name
    required    string    body    **Definition:**
    Extension name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --[N].version
    required    string    body    **Definition:**
    Version number.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --[N].version_attribution
    optional    string    body    **Definition:**
    Version attribute.
    **Constraints**:
    N/A
    **Value range**:
          - **draft**: draft version.
          - **formal**: formal version.
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsPipeline ShowPluginInputs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ShowPluginInputs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "display_name": "value",
    "plugin_attribution": "value",
    "plugin_name": "value",
    "version": "value",
    "version_attribution": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ShowPluginInputs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "data": [
      {
        "default_value": "",
        "description": "Shell Cmd",
        "extend_prop": {
          "api_options": null,
          "api_type": null,
          "disabled_conditions": null,
          "options": null,
          "visible_conditions": null
        },
        "front_data_prop": null,
        "label": "Shell Cmd",
        "layout_content": null,
        "name": "OFFICIAL_SHELL_SCRIPT_INPUT",
        "plugin_name": "official_shell_plugin",
        "required": "true",
        "type": "shell",
        "unique_id": "aac7e571b0d4462ba7962ce1735c4ec3",
        "validation": {
          "max_length": null,
          "min_length": null,
          "regex": null,
          "regex_message": null,
          "required_message": null
        },
        "version": "0.0.2",
        "workspace_id": "*"
      }
    ],
    "display_name": "Execute Shell",
    "plugin_name": "official_shell_plugin"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
