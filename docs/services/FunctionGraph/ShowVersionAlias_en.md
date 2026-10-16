# ShowVersionAlias

This API is used to query the alias of a function version.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/aliases/{{alias_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alias_name
    required    string    path    Alias to be queried.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
```

## Examples

```bash
hcloud FunctionGraph ShowVersionAlias --cli-profile=profileName --project_id=value --alias_name=value --function_urn=value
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
    integer    Traffic shifting by percentage.
  additional_version_strategy.{*}.rules.[N].rule_type
    string    Parameter type.
  additional_version_strategy.{*}.rules.[N].param
    string    Rule parameter name, which can contain only letters, digits, underscores (_), and hyphens (-).
  additional_version_strategy.{*}.rules.[N].op
    string    Rule matching operator. Currently, only = and in are supported.
  additional_version_strategy.{*}.rules.[N].value
    string    Rule value. If op is set to in, the value is a multi-value character string separated by commas (,).
  additional_version_strategy.{*}.combine_type
    string    Rule aggregation mode. and: All rules are met. or: Any rule is met.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "additional_version_weights": {
    "v1": 10
  },
  "alias_urn": "urn:fss:xxxxxxxxxx: 7aad83af3e8d42e99ac194e8419e2c9b:function:default:test:!dev",
  "description": "my dev version",
  "last_modified": "2019-10-31T11:37:58+08:00",
  "name": "dev",
  "version": "latest"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "FSS.1053",
  "error_msg": "Not found the function alias"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
