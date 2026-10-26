# SetDefaulTemplate

Set the default rule set configuration for the language corresponding to each project.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/{{project_id}}/ruleset/{{ruleset_id}}/{{language}}/default`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --language
    required    string    path    Rule Set Language
  --ruleset_id
    required    string    path    Rule Set ID
```

## Examples

```bash
hcloud CodeArtsCheck SetDefaulTemplate --cli-profile=profileName --project_id=value --language=value --ruleset_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
