# UpdatePluginBaseInfo

Update Plugin Base Info

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/agent-plugin/update-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --business_type
    required    string    body    **Definition:**
    Extension service type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --business_type_display_name
    required    string    body    **Definition:**
    Displayed service type of the extension.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --display_name
    required    string    body    **Definition:**
    Displayed extension name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --plugin_name
    required    string    body    **Definition:**
    Unique identifier of the extension.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --description
    optional    string    body    **Definition:**
    Extension description.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --icon_url
    optional    string    body    **Definition:**
    Extension icon URL.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --is_private
    optional    integer    body    **Definition:**
    Whether the extension is private.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --maintainers
    optional    string    body    **Definition:**
    Maintainer.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --plugin_composition_type
    optional    string    body    **Definition:**
    Whether a group consists of multiple steps.
    **Constraints**:
    N/A
    **Value range**:
    - **single**: single-step extension.
    - **multi**: multi-step extension.
    **Default value**:
    N/A
  --region
    optional    string    body    **Definition:**
    Region.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --runtime_attribution
    optional    string    body    **Definition:**
    Running attribute.
    **Constraints**:
    N/A
    **Value range**:
    - **agent**: agent-based running.
    - **agentless**: agentless running.
    **Default value**:
    N/A
  --unique_id
    optional    string    body    **Definition:**
    Extension UUID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_type": "Build",
    "business_type_display_name": "Build",
    "description": "This is a test extension.",
    "display_name": "Test extension.",
    "icon_url": "string",
    "is_private": 0,
    "maintainers": "string",
    "plugin_composition_type": "string",
    "plugin_name": "my-test-plugin",
    "region": "{region}",
    "runtime_attribution": "agent",
    "unique_id": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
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
