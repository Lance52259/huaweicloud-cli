# ShowHealthCheck

This API is used to query details of a health check.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/health-checks/{{health_check_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --health_check_id
    required    string    path    Specifies the health check ID.
```

## Examples

```bash
hcloud GA ShowHealthCheck --cli-profile=profileName --health_check_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "health_check": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enabled": true,
    "endpoint_group_id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "c2b210b2-60c4-449d-91e2-9e9ea1dd7442",
    "interval": 30,
    "max_retries": 1,
    "port": 3333,
    "protocol": "TCP",
    "status": "ACTIVE",
    "timeout": 30,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
