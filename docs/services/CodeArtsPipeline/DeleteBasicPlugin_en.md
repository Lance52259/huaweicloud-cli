# DeleteBasicPlugin

Delete Basic Plugin

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `DELETE /v3/{{domain_id}}/extension/info/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --plugin_name
    required    string    query    The plugin name that needs to be deleted.
  --type
    required    string    query    Delete type, all represents deleting the entire plugin, single represents deleting a single plugin version.
  --version
    optional    string    query    The plugin version that needs to be removed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline DeleteBasicPlugin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline DeleteBasicPlugin --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "plugin_name": "value",
    "type": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline DeleteBasicPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
true
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
