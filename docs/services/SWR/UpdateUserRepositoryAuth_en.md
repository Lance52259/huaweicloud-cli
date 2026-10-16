# UpdateUserRepositoryAuth

Update image permissions.

- Service: SWR (SWR)
- API Version: v2
- Request: `PATCH /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/access`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --[N].auth
    optional    integer    body    User permission. **7**: Manage. **3**: Write. **1**: Read.
  --[N].user_id
    optional    string    body    User ID, which needs to be obtained from IAM.
  --[N].user_name
    optional    string    body    Username, which needs to be obtained from IAM.
```

## Examples

1. Run `hcloud SWR UpdateUserRepositoryAuth --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateUserRepositoryAuth --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth": 1,
    "user_id": "value",
    "user_name": "value"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR UpdateUserRepositoryAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
