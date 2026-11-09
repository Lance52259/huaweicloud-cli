# ApplyCentralNetworkPolicy

This API is used to apply a central network policy.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies/{{policy_id}}/apply`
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
hcloud CC ApplyCentralNetworkPolicy/v3 --cli-profile=profileName --central_network_id=value --domain_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  central_network_policy.id
    string    Instance ID.
  central_network_policy.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  central_network_policy.domain_id
    string    ID of the account that the instance belongs to.
  central_network_policy.state
    string    Central network policy status.
    - **AVAILABLE**: The policy is available.
    - **CANCELING**: The policy is being cancelled.
    - **APPLYING**: The policy is being applied.
    - **FAILED**: The operation on the policy failed.
    - **DELETED**: The policy is deleted.
  central_network_policy.central_network_id
    string    Central network ID.
  central_network_policy.document_template_version
    string    Document template version.
    
    - **2022.08.30**: August 30, 2022
  central_network_policy.is_applied
    boolean    Whether the policy is applied or not.
  central_network_policy.version
    integer    Version of the central network policy.
  central_network_policy.document.default_plane
    string    Name of the default central network plane.
  central_network_policy.document.planes.[N]
    array<string>    Central network plane document.
  central_network_policy.document.er_instances.[N]
    array<string>    Details of the central network.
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

### Successful response example (HTTP 202)

```json
{
  "central_network_policy": {
    "central_network_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "created_at": "2023-10-09T07:00:33.663Z",
    "document": {
      "default_plane": "default-plane",
      "er_instances": [
        {
          "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
          "project_id": "XXX",
          "region_id": "region-abc"
        }
      ],
      "planes": [
        {
          "associate_er_tables": [
            {
              "enterprise_router_id": "c73b26b7-33f0-438d-b440-8e87dfe6fef9",
              "enterprise_router_table_id": "c0d51f20-0313-40f7-a74e-9dccb5da21c0",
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
    "id": "ff51f460-4bbe-4385-b2c4-efbe3318076f",
    "is_applied": false,
    "state": "APPLYING",
    "version": 2
  },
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
  "request_id": "edb137a2c46c5bda0409833359bb649b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
