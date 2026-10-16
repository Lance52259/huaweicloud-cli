# readCciFeatureGates

This API is used to query details about a feature gate.

- Service: CCI (CCI)
- API Version: v2
- Request: `GET /v1/{{project_id}}/feature-gates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCI readCciFeatureGates/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].deprecated
    boolean    Deprecated means the feature will be deprecated. Default doed not return this field. If the feature is about to deprecated, return true.
  [N].description
    string    The description of feature.
  [N].feature
    string    Feature name.
  [N].type
    string    Types of feature values, including "boolean", "int", "list", "string".
  [N].value
    string    Feature value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "description": "List of resources to be sold.",
    "feature": "sale_policy_list",
    "type": "list",
    "value": "[\"general-computing\"]"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
