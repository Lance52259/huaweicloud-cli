# ListPlugins

List Plugins

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/agent-plugin/query-all`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --limit
    required    string    query    Limit
  --offset
    required    string    query    Offset
  --business_type.[N]
    optional    array<string>    body    **Definition:**
    Service type.
    **Constraints**:
    N/A
    **Value range**:
    - **Build**.
    - **Gate**.
    - **Deploy**.
    - **Test**.
    - **Normal**.
    **Default value**:
    N/A
  --maintainer
    optional    string    body    **Definition:**
    Maintainer.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --plugin_attribution
    optional    string    body    **Definition:**
    Extension attribute.
    **Constraints**:
    N/A
    **Value range**:
    - **official**: custom extension.
    - **custom**: basic extension.
    **Default value**:
    N/A
  --plugin_name
    optional    string    body    **Definition:**
    Search criteria-extension name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --regex_name
    optional    string    body    **Definition:**
    Search criteria-match name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPlugins --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPlugins --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_type": [
      {}
    ],
    "maintainer": "string",
    "plugin_attribution": "official",
    "plugin_name": "string",
    "regex_name": "string"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "active": 1,
      "business_type": "Normal",
      "business_type_display_name": "Normal",
      "description": "",
      "display_name": "basic_plugin",
      "icon_url": "",
      "maintainers": "",
      "op_time": "1699355741000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "single",
      "plugin_name": "basic_plugin",
      "refer_count": null,
      "runtime_attribution": "agent",
      "unique_id": "83edd75a8be5406496d9fc63ce6c984e",
      "usage_count": null,
      "version": "",
      "version_attribution": "init",
      "version_description": null,
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    },
    {
      "active": 0,
      "business_type": "Normal",
      "business_type_display_name": "Normal",
      "description": "",
      "display_name": "apie_test",
      "icon_url": "",
      "maintainers": "",
      "op_time": "1699354371000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "multi",
      "plugin_name": "apie_test",
      "refer_count": 0,
      "runtime_attribution": "agent",
      "unique_id": "8287cdb4908741f889ed307d265677d1",
      "usage_count": null,
      "version": "0.0.2",
      "version_attribution": "formal",
      "version_description": "",
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    },
    {
      "active": 1,
      "business_type": "Gate",
      "business_type_display_name": "CodeCheck",
      "description": "",
      "display_name": "dasddasas",
      "icon_url": "",
      "maintainers": "",
      "op_time": "1699325617000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "single",
      "plugin_name": "asdasadsas",
      "refer_count": null,
      "runtime_attribution": "agent",
      "unique_id": "4fccd9e61c424d1298cc9e5f71e7c9e7",
      "usage_count": null,
      "version": "",
      "version_attribution": "init",
      "version_description": null,
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    }
  ],
  "limit": 3,
  "offset": 0,
  "total": 32
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
