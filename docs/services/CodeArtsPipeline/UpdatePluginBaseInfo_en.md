# UpdatePluginBaseInfo

Update Plugin Base Info

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v1/{{domain_id}}/agent-plugin/update-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "business_type": "value",
    "business_type_display_name": "value",
    "description": "value",
    "display_name": "value",
    "icon_url": "value",
    "is_private": 1,
    "maintainers": "value",
    "plugin_composition_type": "value",
    "plugin_name": "value",
    "region": "value",
    "runtime_attribution": "value",
    "unique_id": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
true
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
