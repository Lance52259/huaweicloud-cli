# UpdatePropagationRoutePolicy

This API is used to modify a route policy.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/propagations/{{propagation_id}}/change-route-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --propagation_id
    required    string    path    Propagation ID
  --route_table_id
    required    string    path    Route table ID
  --route_policy.import_policy_id
    optional    string    body    ID of the route policy that controls inbound traffic
```

## Examples

1. Run `hcloud ER UpdatePropagationRoutePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER UpdatePropagationRoutePolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "route_policy": {
      "import_policy_id": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value",
    "propagation_id": "value",
    "route_table_id": "value"
  }
}
```

```bash
hcloud ER UpdatePropagationRoutePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "propagation": {
    "attachment_id": "a5b7d209-dc02-4c46-a51f-805eadd3de64",
    "created_at": "2020-03-11T15:13:31Z",
    "id": "915a14a6-867b-4af7-83d1-70efceb146f9",
    "resource_id": "4e5fe97c-82bc-432e-87d8-06d7e157dffa",
    "resource_type": "vpn",
    "route_policy": {
      "import_route_policy": "c097c4af-a122-4cee-af50-e4052b7bf8d5"
    },
    "route_table_id": "91c013e2-d65a-474e-9177-c3e1799ca726",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
