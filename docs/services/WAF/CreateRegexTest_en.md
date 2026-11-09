# CreateRegexTest

Test regex expression validity and verify regex syntax and matching effect (internally forwards to engine PII detection interface)

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/regex-test/test`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pattern
    required    string    body    Regular expression to be tested
  --text
    optional    string    body    Text content to be matched
```

## Examples

```bash
hcloud WAF CreateRegexTest --cli-profile=profileName --project_id=value --pattern=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the test was successful
  message
    string    Test result message
  matches.[N]
    array<string>    Match result list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "matches": [
    "string"
  ],
  "message": "string",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
