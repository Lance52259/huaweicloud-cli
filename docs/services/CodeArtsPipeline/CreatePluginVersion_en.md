# CreatePluginVersion

Create Plugin Version

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/agent-plugin/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain ID
  --business_type
    required    string    body    **Definition:**
    Service type.
    **Constraints**:
    Enter only letters, digits, hyphens (-), and underscores (_).
    **Value range**:
    1 to 50 characters.
    **Default value**:
    N/A
  --business_type_display_name
    required    string    body    **Definition:**
    Service type of the extension.
    **Constraints**:
    N/A
    **Value range**:
    - **Build**.
    - **Check**.
    - **Deploy**.
    - **Test**.
    - **Normal**.
    **Default value**:
    N/A
  --description
    required    string    body    **Definition:**
    Extension description.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --display_name
    required    string    body    **Definition:**
    Display name.
    **Constraints**:
    Enter only letters, spaces, digits, hyphens (-), underscores (_), and periods (.).
    **Value range**:
    1 to 50 characters.
    **Default value**:
    N/A
  --execution_info.inner_execution_info
    required    object    body    **Definition:**
    Extension execution information.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --plugin_name
    required    string    body    **Definition:**
    Extension name.
    **Constraints**:
    Enter only letters, digits, hyphens (-), and underscores (_).
    **Value range**:
    1 to 50 characters.
    **Default value**:
    N/A
  --runtime_attribution
    required    string    body    **Definition:**
    Running attribute.
    **Constraints**:
    N/A
    **Value range**:
    - **agent**: agent-based running.
    - **agentless**: agentless running.
    **Default value**:
    N/A
  --version
    required    string    body    **Definition:**
    Extension version number.
    **Constraints**:
    The value must be in the format of *x.xx.xx* (for example, **1.0.2**), where *x* is a number ranging from **0** to **99**. *xx* indicates the number following the dot (.). Each *xx* can be a one-digit or two-digit number.
    **Value range**:
    N/A
    **Default value**:
    N/A
  --icon_url
    optional    string    body    **Definition:**
    URL of the extension icon.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --input_info.[N].default_value
    optional    string    body    **Definition:**
    Default value of the extension input configuration. If this parameter is not set, the default value is displayed.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --input_info.[N].layout_content
    optional    string    body    **Definition:**
    Style information.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --input_info.[N].name
    optional    string    body    **Definition:**
    Unique identifier of the extension input configuration.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --input_info.[N].type
    optional    string    body    **Definition:**
    Input type of the extension input configuration.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --input_info.[N].validation
    optional    string    body    **Definition:**
    Regular expression verification rule of the input content in the extension input configuration.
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
    - **1**: private.
    - **0**: public.
    **Default value**:
    **0**.
  --maintainers
    optional    string    body    **Definition:**
    Extension maintainer.
    **Constraints**:
    N/A
    **Value range**:
    N/A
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
  --unique_id
    optional    string    body    **Definition**:
    Extension ID. Obtain the ID by calling the API for [querying the extension details](ShowPluginVersion.xml). **unique_id** indicates extension ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --version_description
    optional    string    body    **Definition:**
    Description of the minor version of the extension.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline CreatePluginVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreatePluginVersion --skeleton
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
    "execution_info": {
      "inner_execution_info": "value"
    },
    "icon_url": "string",
    "input_info": [
      {
        "default_value": "string",
        "layout_content": "string",
        "name": "string",
        "type": "string",
        "validation": "string"
      }
    ],
    "is_private": 0,
    "maintainers": "string",
    "plugin_name": "my-test-plugin",
    "region": "{region}",
    "runtime_attribution": "agent",
    "unique_id": "string",
    "version": "0.0.1",
    "version_description": "Version 0.0.1, new changes"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline CreatePluginVersion --cli-profile=profileName --cli-jsonInput=request.json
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
