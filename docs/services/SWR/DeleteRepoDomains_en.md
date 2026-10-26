# DeleteRepoDomains

Delete a shared account.

- Service: SWR (SWR)
- API Version: v2
- Request: `DELETE /v2/manage/namespaces/{{namespace}}/repositories/{{repository}}/access-domains/{{access_domain}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access_domain
    required    string    path    Shared tenant name
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
```

## Examples

```bash
hcloud SWR DeleteRepoDomains --cli-profile=profileName --access_domain=value --namespace=value --repository=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
