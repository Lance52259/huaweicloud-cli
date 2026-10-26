# CreateCentralNetwork

This API is used to create a central network.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-networks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --central_network
    required    object    body    -
  --central_network.name
    required    string    body    Instance name.
  --central_network.auto_associate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Association.
  --central_network.auto_propagate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Propagation.
  --central_network.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --central_network.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
  --central_network.policy_document.default_plane
    optional    string    body    Name of the default central network plane.
  --central_network.policy_document.er_instances.[N]
    optional    object    body    List of the enterprise routers on a central network.
  --central_network.policy_document.er_instances.[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network.policy_document.er_instances.[N].project_id
    optional    string    body    Project ID.
  --central_network.policy_document.er_instances.[N].region_id
    optional    string    body    Region ID.
  --central_network.policy_document.planes.[N]
    optional    object    body    List of the central network planes.
  --central_network.policy_document.planes.[N].associate_er_tables.[N]
    optional    object    body    List of the enterprise routers on a central network.
  --central_network.policy_document.planes.[N].associate_er_tables.[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network.policy_document.planes.[N].associate_er_tables.[N].enterprise_router_table_id
    optional    string    body    ID of the enterprise router route table.
  --central_network.policy_document.planes.[N].associate_er_tables.[N].project_id
    optional    string    body    Project ID.
  --central_network.policy_document.planes.[N].associate_er_tables.[N].region_id
    optional    string    body    Region ID.
  --central_network.policy_document.planes.[N].custom_er_connections.[N]
    optional    object    body    Custom attachment on an enterprise router added to a central network.
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N]
    optional    object    body    -
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].enterprise_router_table_id
    optional    string    body    ID of the enterprise router route table.
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].project_id
    optional    string    body    Project ID.
  --central_network.policy_document.planes.[N].custom_er_connections.[N].connection.[N].region_id
    optional    string    body    Region ID.
  --central_network.policy_document.planes.[N].custom_er_connections.[N].index
    optional    integer    body    Connection number.
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N]
    optional    object    body    Whether to exclude the connections to enterprise routers on the central network.
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N].enterprise_router_id
    optional    string    body    Enterprise router ID.
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N].project_id
    optional    string    body    Project ID.
  --central_network.policy_document.planes.[N].exclude_er_connections.[N].[N].region_id
    optional    string    body    Region ID.
  --central_network.policy_document.planes.[N].is_full_mesh
    optional    boolean    body    Whether the full mesh is used.
  --central_network.tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --central_network.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCentralNetwork/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCentralNetwork/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "central_network": {
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "description": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "policy_document": {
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
            "is_full_mesh": true
          }
        ]
      },
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCentralNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "central_network": {
    "created_at": "2023-10-09T06:22:40.856Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "name": "name",
    "state": "CREATING",
    "updated_at": "2023-10-09T06:22:40.856Z"
  },
  "request_id": "e9837622a6d4f31e4417b5432f42fafe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
