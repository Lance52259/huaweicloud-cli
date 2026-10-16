# AssociateRouteTable

This API is used to create a route association. Each attachment only can be associated with one route table of its enterprise router for packet forwarding.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/associate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Idempotence identifier
  --er_id
    required    string    path    Enterprise router ID
  --route_table_id
    required    string    path    Route table ID
  --attachment_id
    optional    string    body    Unique ID of the attachment
  --route_policy.export_policy_id
    optional    string    body    ID of the route policy that controls outbound traffic
```

## Examples

1. Run `hcloud ER AssociateRouteTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER AssociateRouteTable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "attachment_id": "value",
    "route_policy": {
      "export_policy_id": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value",
    "route_table_id": "value"
  }
}
```

```bash
hcloud ER AssociateRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "association": {
    "attachment_id": "a5b7d209-dc02-4c46-a51f-805eadd3de64",
    "created_at": "2020-03-11T15:13:31",
    "id": "915a14a6-867b-4af7-83d1-70efceb146f9",
    "resource_id": "4e5fe97c-82bc-432e-87d8-06d7e157dffa",
    "resource_type": "vpc",
    "route_policy": {
      "export_policy_id": ""
    },
    "route_table_id": "91c013e2-d65a-474e-9177-c3e1799ca726",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
