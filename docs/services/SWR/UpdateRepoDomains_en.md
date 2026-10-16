# UpdateRepoDomains

Update a shared account.

- Service: SWR (SWR)
- API Version: v2
- Request: `PATCH /v2/manage/namespaces/{{namespace}}/repositories/{{repository}}/access-domains/{{access_domain}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access_domain
    required    string    path    Shared account name
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --deadline
    required    string    body    Deadline, in UTC format **forever** indicates permanently valid.
  --permit
    required    string    body    Currently, only the **read** permission is supported.
  --description
    optional    string    body    Description This parameter is left blank by default.
```

## Examples

1. Run `hcloud SWR UpdateRepoDomains --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateRepoDomains --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "deadline": "value",
    "description": "value",
    "permit": "value"
  },
  "path": {
    "access_domain": "value",
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR UpdateRepoDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
