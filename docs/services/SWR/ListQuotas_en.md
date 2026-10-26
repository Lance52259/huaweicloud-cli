# ListQuotas

Obtain quota information.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/projects/{{project_id}}/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud SWR ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].quota_limit
    integer    Quota limit
  quotas.[N].quota_key
    string    Quota type
  quotas.[N].unit
    string    Unit
  quotas.[N].used
    integer    Used quota
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "quota_key": "namespace",
      "quota_limit": 15,
      "unit": "",
      "used": "\u00011\n"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
