# UpdateVersionAlias

This API is used to modify the alias of a function version.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/aliases/{{alias_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alias_name
    required    string    path    Alias to be modified.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --version
    required    string    body    Version corresponding to the alias.
  --additional_version_strategy.{*}.combine_type
    optional    string    body    Rule aggregation mode. and: All rules are met. or: Any rule is met.
  --additional_version_strategy.{*}.rules.[N].op
    optional    string    body    Rule matching operator. Currently, only = and in are supported.
  --additional_version_strategy.{*}.rules.[N].param
    optional    string    body    Rule parameter name, which can contain only letters, digits, underscores (_), and hyphens (-).
  --additional_version_strategy.{*}.rules.[N].rule_type
    optional    string    body    Parameter type.
  --additional_version_strategy.{*}.rules.[N].value
    optional    string    body    Rule value. If op is set to in, the value is a multi-value character string separated by commas (,).
  --additional_version_weights.{*}
    optional    integer    body    Dark launch information.
  --description
    optional    string    body    Description of the alias.
```

## Examples

1. Run `hcloud FunctionGraph UpdateVersionAlias --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph UpdateVersionAlias --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "additional_version_strategy": {
      "{*}": {
        "combine_type": "value",
        "rules": [
          {
            "op": "value",
            "param": "value",
            "rule_type": "value",
            "value": "value"
          }
        ]
      }
    },
    "additional_version_weights": {
      "{*}": 1
    },
    "description": "value",
    "version": "value"
  },
  "path": {
    "alias_name": "value",
    "function_urn": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud FunctionGraph UpdateVersionAlias --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Alias to be queried.
  version
    string    Version corresponding to the alias.
  description
    string    Description of the alias.
  last_modified
    string    Time when the alias was last modified.
  alias_urn
    string    URN of the alias.
  additional_version_weights.{*}
    integer    Dark launch information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "additional_version_weights": {
    "v1": 10
  },
  "alias_urn": "urn:fss:xxxxxxxx: 7aad83af3e8d42e99ac194e8419e2c9b:function:default:test:!dev",
  "description": "",
  "last_modified": "2019-10-31T11:37:58+08:00",
  "name": "dev",
  "version": "latest"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
