# ShowQuotaSets

This API is used to query the DeH quota of a tenant.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/quota-sets/{{tenant_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tenant_id
    required    string    path    -
  --resource
    optional    string    query    -
```

## Examples

```bash
hcloud DeH ShowQuotaSets --cli-profile=profileName --project_id=value --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quota_set.[N].resource
    string    -
  quota_set.[N].hard_limit
    integer    -
  quota_set.[N].used
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota_set": [
    {
      "hard_limit": 5,
      "resource": "c1",
      "used": 2
    },
    {
      "hard_limit": 5,
      "resource": "m1",
      "used": 0
    },
    {
      "hard_limit": 5,
      "resource": "h1",
      "used": 2
    },
    {
      "hard_limit": 5,
      "resource": "d1",
      "used": 2
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
