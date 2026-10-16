# ShowEndpointGroup

This API is used to query details of an endpoint group.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/endpoint-groups/{{endpoint_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --endpoint_group_id
    required    string    path    Specifies the endpoint group ID.
```

## Examples

```bash
hcloud GA ShowEndpointGroup --cli-profile=profileName --endpoint_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint_group": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "endpoint-group description",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "listeners": [
      {
        "id": "1b11747a-b139-492f-9692-2df0b1c87193"
      }
    ],
    "name": "endpoint-group-name",
    "region_id": "ap-southeast-1",
    "status": "ACTIVE",
    "traffic_dial_percentage": 10,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
