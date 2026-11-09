# ListCentralNetworkPolicyChangeSet

This API is used query the changes between the current policy and an applied policy.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies/{{policy_id}}/change-set`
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
  --policy_id
    required    string    path    Central network policy ID.
```

## Examples

```bash
hcloud CC ListCentralNetworkPolicyChangeSet/v3 --cli-profile=profileName --central_network_id=value --domain_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  central_network_policy_change_set.[N].operation_id
    string    Operation on a central network.
    
    - **CreateCentralNetworkPlane**: Add a central network plane.
    - **DeleteCentralNetworkPlane**: Remove a central network plane.
    - **UpdateCentralNetworkPlane**: Update a central network plane.
    - **CreateCentralNetworkErInstance**: Add an enterprise router as an attachment on a central network.
    - **DeleteCentralNetworkErInstance**: Remove an enterprise router from a central network.
    - **CreateCentralNetworkErConnection**: Create a connection between enterprise routers on a central network.
    - **DeleteCentralNetworkErConnection**: Delete a connection between enterprise routers from a central network.
    - **CreateCentralNetworkErTable**: Add an enterprise router route table as an attachment on a central network.
    - **DeleteCentralNetworkErTable**: Remove an enterprise router route table from a central network.
    - **SwitchCentralNetworkErTable**: Change an enterprise router route table on a central network.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network_policy_change_set": [
    {
      "newest_central_network_plane": {
        "associate_er_tables": [
          {
            "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
            "enterprise_router_table_id": "c0d51f20-0313-40f7-a74e-9dccb5da21c0",
            "project_id": "XXX",
            "region_id": "region-abc"
          }
        ],
        "is_default": true,
        "name": "default-plane"
      },
      "operation_id": "UpdateCentralNetworkPlane",
      "original_central_network_plane": {
        "associate_er_tables": [
          {
            "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
            "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
            "project_id": "XXX",
            "region_id": "region-abc"
          }
        ],
        "is_default": true,
        "name": "default-plane"
      }
    },
    {
      "create_central_network_er_instance": {
        "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "CreateCentralNetworkErInstance"
    },
    {
      "delete_central_network_er_instance": {
        "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "DeleteCentralNetworkErInstance"
    },
    {
      "central_network_plane_name": "default-plane",
      "create_central_network_er_connection": [
        {
          "enterprise_router_id": "c9c9c756-6984-4866-bab7-5b55c81594bd",
          "enterprise_router_table_id": "58613052-f9d4-4fa4-a3f0-6d6873190826",
          "project_id": "XXX",
          "region_id": "region-abc-1"
        },
        {
          "enterprise_router_id": "58fad9c1-b4bd-4622-84e4-a0fcb2423601",
          "enterprise_router_table_id": "a5347056-e29f-4192-9256-e151c61f854c",
          "project_id": "8d01a037388442f6a2e435f4f30860a3",
          "region_id": "region-abc-2"
        }
      ],
      "index": 0,
      "operation_id": "CreateCentralNetworkErConnection"
    },
    {
      "central_network_plane_name": "default-plane",
      "delete_central_network_er_connection": [
        {
          "enterprise_router_id": "c9c9c756-6984-4866-bab7-5b55c81594bd",
          "enterprise_router_table_id": "58613052-f9d4-4fa4-a3f0-6d6873190826",
          "project_id": "XXX",
          "region_id": "region-abc-1"
        },
        {
          "enterprise_router_id": "58fad9c1-b4bd-4622-84e4-a0fcb2423601",
          "enterprise_router_table_id": "a5347056-e29f-4192-9256-e151c61f854c",
          "project_id": "8d01a037388442f6a2e435f4f30860a3",
          "region_id": "region-abc-2"
        }
      ],
      "index": 1,
      "operation_id": "DeleteCentralNetworkErConnection"
    },
    {
      "central_network_plane_name": "default-plane",
      "create_central_network_er_table": {
        "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
        "enterprise_router_table_id": "c0d51f20-0313-40f7-a74e-9dccb5da21c0",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "CreateCentralNetworkErTable"
    },
    {
      "central_network_plane_name": "default-plane",
      "delete_central_network_er_table": {
        "enterprise_router_id": "395b0884-aab4-4bf0-8cb8-7f2da26708dd",
        "enterprise_router_table_id": "cc542128-5c2d-402a-8960-53bb2ed9484e",
        "project_id": "XXX",
        "region_id": "region-abc"
      },
      "operation_id": "DeleteCentralNetworkErTable"
    },
    {
      "central_network_plane_name": "default-plane",
      "operation_id": "SwitchCentralNetworkErTable",
      "switch_central_network_er_table": {
        "enterprise_router_id": "5cc75ed0-bd6c-3af4-663b-caba3315bb08",
        "new_enterprise_router_table_id": "b705f49e-df88-eaf3-3aeb-95d534138158",
        "original_enterprise_router_table_id": "b705f49e-df88-eaf3-3aeb-95d534138156",
        "project_id": "XXX",
        "region_id": "region-abc"
      }
    }
  ],
  "page_info": {
    "current_count": 5
  },
  "request_id": "a334adc3e2cba87855de6f3ab58b9db5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
