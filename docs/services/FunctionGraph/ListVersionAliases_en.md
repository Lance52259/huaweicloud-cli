# ListVersionAliases

This API is used to query the versions and aliases of a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/aliases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
```

## Examples

```bash
hcloud FunctionGraph ListVersionAliases --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    Alias to be queried.
  [N].version
    string    Version corresponding to the alias.
  [N].description
    string    Description of the alias.
  [N].last_modified
    string    Time when the alias was last modified.
  [N].alias_urn
    string    URN of the alias.
  [N].additional_version_weights.{*}
    integer    Dark launch information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "additional_version_weights": {
      "v1": 10
    },
    "alias_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:xxxxx:!a1",
    "description": "",
    "last_modified": "2019-10-31T11:37:58+08:00",
    "name": "a1",
    "version": "latest"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
