# ShowPluginVersion

Show plugin version details

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v1/{{domain_id}}/agent-plugin/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --plugin_name
    required    string    query    Plugin Name
  --version
    optional    string    query    Version
```

## Examples

```bash
hcloud CodeArtsPipeline ShowPluginVersion --cli-profile=profileName --domain_id=value --plugin_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "display_name": "apie_test222",
  "input_info": [],
  "op_time": "1699358542000",
  "op_user": "devcloud_devcloud_h00485561_01",
  "outputs": [],
  "plugin_attribution": "custom",
  "plugin_composition_type": "multi",
  "plugin_execution": {
    "basic_instance_id": "036d51108a0b48eeb876fb6341ee7615",
    "execution_type": "COMPOSITE",
    "logic_id": "",
    "plugin_name": "apie_test",
    "steps": [
      {
        "name": "Execute Shell",
        "task": "official_shell_plugin",
        "variables": {
          "OFFICIAL_SHELL_SCRIPT_INPUT": "env"
        }
      }
    ],
    "version": "0.0.4",
    "workspace_id": "ce8df55870164338a72d7e828a966a2a"
  },
  "plugin_name": "apie_test",
  "runtime_attribution": "agent",
  "unique_id": "036d51108a0b48eeb876fb6341ee7615",
  "version": "0.0.4",
  "version_attribution": "formal",
  "version_description": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
