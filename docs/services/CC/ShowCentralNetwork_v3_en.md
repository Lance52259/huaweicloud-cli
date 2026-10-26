# ShowCentralNetwork

This API is used to query the details about a central network.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-networks/{{central_network_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
```

## Examples

```bash
hcloud CC ShowCentralNetwork/v3 --cli-profile=profileName --central_network_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network": {
    "created_at": "2023-10-09T06:22:40.856Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T06:22:40.856Z"
  },
  "request_id": "ebfebe2205832c9ed7c3d1131041cc0f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
