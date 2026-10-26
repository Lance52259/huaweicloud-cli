# ShowBasicPlugin

Show Basic Plugin

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v3/{{domain_id}}/extension/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --plugin_name
    required    string    query    Plugin Name
  --version
    required    string    query    Version
```

## Examples

```bash
hcloud CodeArtsPipeline ShowBasicPlugin --cli-profile=profileName --domain_id=value --plugin_name=value --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "Test",
  "description": "",
  "execution": {
    "sha256": "4fa52dab3fb72847e4da5f00295a96fce8892f301d384efe9b776aa1731ba8f0",
    "target": "Shell",
    "type": "scripts/test.sh"
  },
  "friendly_name": "CTS2",
  "inputs": [
    {
      "default_value": "",
      "description": "Sample String",
      "extend_prop": {
        "api_options": null,
        "api_type": null,
        "disabled_conditions": null,
        "options": null,
        "visible_conditions": null
      },
      "label": "input",
      "name": "SHELL_PLUGIN",
      "required": true,
      "type": "input",
      "validation": {
        "max_length": null,
        "min_length": null,
        "regex": null,
        "regex_message": null,
        "required_message": null
      }
    }
  ],
  "name": "basic-CTS",
  "outputs": [
    {
      "description": "problem",
      "name": "problem",
      "type": "output"
    }
  ],
  "type": "Task",
  "version": "2.3.5",
  "version_description": "Execute Shell"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
