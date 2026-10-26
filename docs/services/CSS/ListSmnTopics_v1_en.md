# ListSmnTopics

This API is used to obtain available SMN topics for intelligent O&M alarms.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/domains/{{domain_id}}/ai-ops/smn-topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Account ID.
```

## Examples

```bash
hcloud CSS ListSmnTopics/v1 --cli-profile=profileName --project_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topicsName.[N]
    array<string>    Subject Name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topicsName": [
    "aiops-test"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
