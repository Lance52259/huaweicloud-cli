# ShowNetworkInstance

This API is used to query the details about a network instance.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/network-instances/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud CC ShowNetworkInstance/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network_instance": {
    "cidrs": [
      "192.168.1.0/24"
    ],
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T09:33:15Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_domain_id": "",
    "instance_id": "XXX",
    "name": "",
    "project_id": "XXX",
    "region_id": "region-abc",
    "status": "ACTIVE",
    "type": "vpc",
    "updated_at": "2023-09-20T09:33:16Z"
  },
  "request_id": "b961d5fcda6b993b5b750f1b96e484e0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
