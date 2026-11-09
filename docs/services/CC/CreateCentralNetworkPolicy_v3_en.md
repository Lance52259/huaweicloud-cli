# CreateCentralNetworkPolicy

This API is used to add a central network policy. A policy cannot be modified. If the policy cannot meet your requirements, you need to add a new policy.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies`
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
  --central_network_policy_document.default_plane
    required    string    body    Name of the default central network plane.
  --central_network_policy_document.planes.[N]
    required    array<string>    body    Central network plane document.
  --central_network_policy_document.er_instances.[N]
    optional    array<string>    body    Details of the central network.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateCentralNetworkPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "central_network_policy_document": {
      "default_plane": "default-plane",
      "er_instances": [
        {}
      ],
      "planes": [
        {}
      ]
    }
  },
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateCentralNetworkPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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
```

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
