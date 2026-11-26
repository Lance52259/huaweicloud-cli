# readCciFeatureGates

This API is used to query details about a feature gate.

- Service: CCI (CCI)
- API Version: v2
- Request: `GET /v1/{{project_id}}/feature-gates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CCI readCciFeatureGates/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
