# DeleteCustomRegex

Delete a regex entry

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/aiguard/custom-regex-sets/{{regex_set_id}}/regexes/{{regex_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --regex_id
    required    string    path    Regex ID
  --regex_set_id
    required    string    path    Regex set ID
```

## Examples

```bash
hcloud WAF DeleteCustomRegex --cli-profile=profileName --project_id=value --regex_id=value --regex_set_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
