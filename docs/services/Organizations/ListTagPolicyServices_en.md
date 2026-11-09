# ListTagPolicyServices

This API is used to list the resources types that support enforcement with tag policies.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/tag-policy-services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud Organizations ListTagPolicyServices --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  services.[N].service_name
    string    The service name of the service.
  services.[N].resource_types.[N]
    array<string>    Resource type.
  services.[N].support_all
    boolean    Whether resource_type support all services (wildcard *).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "services": [
    {
      "resource_types": [
        "account",
        "ou"
      ],
      "service_name": "string",
      "support_all": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
