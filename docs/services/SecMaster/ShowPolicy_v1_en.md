# ShowPolicy

This API is used to query policy view objects.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/policys/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Secmaster-Version
    required    string    header    Service version, for example, 25.5.0.
  --policy_id
    required    string    path    **Definition**
    Policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowPolicy/v1 --cli-profile=profileName --project_id=value --X-Secmaster-Version=value --policy_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Return code.
  message
    string    Returned information.
  data
    object    Return data.
  request_id
    string    Request ID.
  success
    boolean    Success status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "aggs_data_objects": [],
    "create_time": "2025-12-04T14:58:50.256Z+0800",
    "data_object": {
      "block_age": {
        "is_block_ageing": false
      },
      "block_target": "1.1.1.1",
      "create_time": "2025-12-04T14:58:50.256Z+0800",
      "creator_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "creator_name": "userName",
      "dataclass_id": "fcd0d00a-18a2-39f8-854d-49e86f5c5b10",
      "defense_policy_object": {
        "defense_block_status": "SUCCESS",
        "defense_connection_id": "9a9d7deb-c8e0-3adb-b9ac-14b2f0944798",
        "defense_connection_name": "VPC",
        "defense_connection_region_id": "regionId",
        "defense_connection_region_name": "regionId",
        "defense_id": "6d26ccce-6232-4a25-9503-738f782c20dd",
        "defense_modifier_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
        "defense_modifier_name": "userName",
        "defense_policy_id": "6f4465f2-4cf7-4b3a-93ce-7de24bcece7d",
        "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
        "defense_type": "VPC",
        "defense_update_time": "2025-12-04T14:58:50.136+08:00",
        "target_enterprise_id": "0",
        "target_enterprise_name": "default",
        "target_project_id": "15645222e8744afa985c93dab6341da6",
        "target_project_name": "regionId"
      },
      "description": "",
      "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
      "domain_name": "domainName",
      "environment": {
        "domain_id": "ac7438b990ef4a37b741004eb45e8bf4",
        "domain_name": "domainName",
        "project_id": "15645222e8744afa985c93dab6341da6",
        "project_name": "regionId",
        "region_id": "regionId",
        "region_name": "regionId",
        "vendor_type": "Cloud"
      },
      "id": "3283560a-6282-4d5e-9d12-8e8655881f92",
      "is_deleted": false,
      "labels": "",
      "modifier_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "modifier_name": "userName",
      "policy_category": "BLOCK",
      "policy_direction": "INGRESS",
      "policy_task_id": "82516118-b0cc-42f4-98e0-8421dcd4cade",
      "policy_task_name": "userName-VPC-20251204145850",
      "policy_type": {
        "category": "defense direction",
        "id": "4d67fe756fcefbf60337e5c8debdff6d",
        "policy_type": "Source Ip"
      },
      "project_id": "15645222e8744afa985c93dab6341da6",
      "region_id": "regionId",
      "trigger_flag": true,
      "update_time": "2025-12-04T14:58:52.534Z+0800",
      "workspace_id": "ea956472-44a9-47d6-808b-03b95d06f355"
    },
    "dataclass_ref": {
      "id": "fcd0d00a-18a2-39f8-854d-49e86f5c5b10",
      "name": "Policy"
    },
    "format_version": 0,
    "id": "3283560a-6282-4d5e-9d12-8e8655881f92",
    "project_id": "",
    "update_time": "2025-12-04T14:58:52.534Z+0800",
    "version": 0,
    "workspace_id": ""
  },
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
