# UpdateLinkAggregationGroup

This API is used to update a LAG, including the name and description.

- Service: DC (DC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dcaas/link-aggregation-groups/{{dc_lag_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dc_lag_id
    required    string    path    Specifies the LAG ID.
  --link_aggregation_group.associate_dc.[N]
    optional    array<string>    body    Lists the IDs of connections to be added to the LAG.
  --link_aggregation_group.description
    optional    string    body    Provides supplementary information about the LAG.
  --link_aggregation_group.disassociate_dc.[N]
    optional    array<string>    body    Lists the IDs of connections to be deleted from the LAG.
  --link_aggregation_group.min_up_num
    optional    integer    body    Specifies the lower threshold of active links in a LAG. When the number of active links is smaller than the lower threshold, the LAG status changes to **Down**.
  --link_aggregation_group.name
    optional    string    body    Specifies the LAG name.
```

## Examples

1. Run `hcloud DC UpdateLinkAggregationGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC UpdateLinkAggregationGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "link_aggregation_group": {
      "associate_dc": [
        {}
      ],
      "description": "value",
      "disassociate_dc": [
        {}
      ],
      "min_up_num": 1,
      "name": "value"
    }
  },
  "path": {
    "dc_lag_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DC UpdateLinkAggregationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "link_aggregation_group": {
    "admin_state_up": null,
    "apply_time": "2023-06-14T07:29:25.000Z",
    "create_time": "2023-06-14T07:29:25.000Z",
    "description": "to bj1",
    "device_id": "26.151.63.100",
    "enterprise_project_id": 0,
    "id": "a7c5ce8a-62a8-433e-94af-d1894effce59",
    "min_up_num": 1,
    "name": "Lag02-02",
    "public_border_group": null,
    "status": "DOWN",
    "tenant_id": "ed28c294165741faaeccab26913122a1",
    "work_mode": "Static"
  },
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
