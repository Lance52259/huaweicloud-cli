# ShowQuotas

This API is used to query the GeminiDB resource quota for a tenant.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/quotas`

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
hcloud GaussDBforNoSQL ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].quota
    integer    Indicates the existing quota. If the parameter is set to 0, it indicates that no limit is set for resources.
  quotas.resources.[N].type
    string    Indicates the quota resource type. Only the instance type is supported.
  quotas.resources.[N].used
    integer    Indicates the number of the used instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 200,
        "type": "instance",
        "used": 58
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
