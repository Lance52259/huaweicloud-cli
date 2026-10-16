# CreateCentralNetworkPolicy

This API is used to add a central network policy. A policy cannot be modified. If the policy cannot meet your requirements, you need to add a new policy.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
  --central_network_policy_document.default_plane
    required    string    body    Name of the default central network plane.
  --central_network_policy_document.planes.[N].name
    required    string    body    Instance name.
  --central_network_policy_document.er_instances.[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network_policy_document.er_instances.[N].project_id
    optional    string    body    Project ID.
  --central_network_policy_document.er_instances.[N].region_id
    optional    string    body    Region ID.
  --central_network_policy_document.planes.[N].associate_er_tables.[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network_policy_document.planes.[N].associate_er_tables.[N].enterprise_router_table_id
    optional    string    body    ID of the enterprise router route table.
  --central_network_policy_document.planes.[N].associate_er_tables.[N].project_id
    optional    string    body    Project ID.
  --central_network_policy_document.planes.[N].associate_er_tables.[N].region_id
    optional    string    body    Region ID.
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_table_id
    optional    string    body    ID of the enterprise router route table.
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].project_id
    optional    string    body    Project ID.
  --central_network_policy_document.planes.[N].custom_er_connections.[N].connection.[N].region_id
    optional    string    body    Region ID.
  --central_network_policy_document.planes.[N].custom_er_connections.[N].index
    optional    integer    body    Connection number.
  --central_network_policy_document.planes.[N].exclude_er_connections.[N].[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network_policy_document.planes.[N].exclude_er_connections.[N].[N].project_id
    optional    string    body    Project ID.
  --central_network_policy_document.planes.[N].exclude_er_connections.[N].[N].region_id
    optional    string    body    Region ID.
  --central_network_policy_document.planes.[N].is_full_mesh
    optional    boolean    body    Whether the full mesh is used.
```

## Examples

1. Run `hcloud CC CreateCentralNetworkPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "central_network_policy_document": {
      "default_plane": "value",
      "er_instances": [
        {
          "enterprise_router_id": "value",
          "project_id": "value",
          "region_id": "value"
        }
      ],
      "planes": [
        {
          "associate_er_tables": [
            {
              "enterprise_router_id": "value",
              "enterprise_router_table_id": "value",
              "project_id": "value",
              "region_id": "value"
            }
          ],
          "custom_er_connections": [
            {
              "connection": [
                {
                  "enterprise_router_id": "value",
                  "enterprise_router_table_id": "value",
                  "project_id": "value",
                  "region_id": "value"
                }
              ],
              "index": 1
            }
          ],
          "exclude_er_connections": [
            {
              "enterprise_router_id": "value",
              "project_id": "value",
              "region_id": "value"
            }
          ],
          "is_full_mesh": true,
          "name": "value"
        }
      ]
    }
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "central_network_policy": {
    "central_network_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "created_at": "2023-10-09T06:22:40.857Z",
    "document": {
      "default_plane": "default-plane",
      "er_instances": [
        {
          "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
          "project_id": "XXX",
          "region_id": "region-abc"
        }
      ],
      "planes": [
        {
          "associate_er_tables": [
            {
              "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
              "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
              "project_id": "XXX",
              "region_id": "region-abc"
            }
          ],
          "name": "default-plane"
        }
      ]
    },
    "document_template_version": "2022.08.30",
    "domain_id": "XXX",
    "id": "f03478aa-3975-4ca7-9fb2-b49428a01636",
    "is_applied": true,
    "state": "AVAILABLE",
    "version": 1
  },
  "request_id": "76bfd2b0d492d0e479fbbd3981869c12"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
