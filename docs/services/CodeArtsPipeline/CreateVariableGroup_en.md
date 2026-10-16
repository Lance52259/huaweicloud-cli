# CreateVariableGroup

Create Variable Group

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipeline/variable/group/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    **Definition:**
    Parameter group name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --description
    optional    string    body    **Definition:**
    Description details.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].description
    optional    string    body    **Definition:**
    Parameter description.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].is_secret
    optional    boolean    body    **Definition:**
    Private parameter or not.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The parameter is private.
    - **false**: The parameter is not private.
    **Default value**:
    N/A
  --variables.[N].name
    optional    string    body    **Definition:**
    Parameter name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].sequence
    optional    integer    body    **Definition:**
    Sequence number of a parameter.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].type
    optional    string    body    **Definition:**
    Parameter type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].value
    optional    string    body    **Definition:**
    Default parameter value.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsPipeline CreateVariableGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreateVariableGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "variables": [
      {
        "description": "value",
        "is_secret": true,
        "name": "value",
        "sequence": 1,
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline CreateVariableGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pipeline_variable_group_id": "66d40ba4e3da4505aaaf7e9de9860b6e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
