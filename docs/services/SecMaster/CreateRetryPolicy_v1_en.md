# CreateRetryPolicy

This API is used to create a retry emergency policy.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/policys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Secmaster-Version
    required    string    header    Service version, for example, 25.5.0.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action_type
    required    string    query    Operation type. The value can be **create** or **retry**.
  --data_object.account_scope
    optional    string    body    Account scope.
  --data_object.block_age.block_ageing
    optional    string    body    Aging time. The value is a timestamp, in ms.
  --data_object.block_age.is_block_ageing
    optional    boolean    body    Whether to block aging.
  --data_object.block_target
    optional    string    body    Policy object.
  --data_object.defense_policy_list.[N].defense_connection_id
    optional    string    body    Operation connection ID.
  --data_object.defense_policy_list.[N].defense_connection_name
    optional    string    body    Operation connection name.
  --data_object.defense_policy_list.[N].defense_connection_region_id
    optional    string    body    Region ID for the defense layer policy.
  --data_object.defense_policy_list.[N].defense_connection_region_name
    optional    string    body    Region for the defense layer policy.
  --data_object.defense_policy_list.[N].defense_type
    optional    string    body    Defense layer service.
  --data_object.defense_policy_list.[N].target_enterprise_id
    optional    string    body    Enterprise project ID.
  --data_object.defense_policy_list.[N].target_enterprise_name
    optional    string    body    Enterprise project name.
  --data_object.defense_policy_list.[N].target_project_id
    optional    string    body    Project ID for the defense layer policy.
  --data_object.defense_policy_list.[N].target_project_name
    optional    string    body    Project ID for the defense layer policy.
  --data_object.description
    optional    string    body    Description.
  --data_object.eps_scope
    optional    string    body    Enterprise project scope.
  --data_object.labels
    optional    string    body    Tag.
  --data_object.policy_category
    optional    string    body    Type. The value can be **WHITE** or **BLOCK**. **WHITE**: Objects such as IP addresses will be added to the whitelist. **BLOCK**: The objects such as IP addresses will be added to the blacklist.
  --data_object.policy_direction
    optional    string    body    Inbound or outbound.
  --data_object.policy_type.policy_type
    optional    string    body    Block type. Options: **User Name**, **Source Ip**, and **Domain Name**.
  --data_object.region_id
    optional    string    body    Region ID.
  --data_object.region_scope
    optional    string    body    Region range.
  --data_object.retry_list.[N]
    optional    array<string>    body    Retry policy ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateRetryPolicy/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateRetryPolicy/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_object": {
      "account_scope": "Account name list. Use commas (,) to separate multiple account names. If all accounts are used, set the parameter to **ALL**.",
      "block_age": {
        "block_ageing": "1752225706000",
        "is_block_ageing": true
      },
      "block_target": "192.168.1.1",
      "defense_policy_list": [
        {
          "defense_connection_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
          "defense_connection_name": "WAF",
          "defense_connection_region_id": "regionId",
          "defense_connection_region_name": "string",
          "defense_type": "WAF",
          "target_enterprise_id": "blocked/unblocked",
          "target_enterprise_name": "string",
          "target_project_id": "string",
          "target_project_name": "string"
        }
      ],
      "description": "description",
      "eps_scope": "Enterprise project ID list. Use commas (,) to separate multiple enterprise project IDs. If all enterprise projects are used, set the parameter to **ALL**.",
      "labels": "Blacklist-based blocking.",
      "policy_category": "WHITE",
      "policy_direction": "**INGRESS**: inbound. **EGRESS**: outbound. **DEFAULT**: default",
      "policy_type": {
        "policy_type": "Source Ip"
      },
      "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
      "region_scope": "Region ID list. Use commas (,) to separate multiple region IDs. **CURRENT**: current region. **ALL**: all regions.",
      "retry_list": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "action_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateRetryPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  data
    string    Delivered task ID.
  message
    string    Status Information.
  request_id
    string    Request ID.
  success
    boolean    Request status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": "b724da59-81db-4dc9-b059-d519869e9a41",
  "message": "",
  "request_id": "",
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
