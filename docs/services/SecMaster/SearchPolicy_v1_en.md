# SearchPolicy

This API is used to query the policy view list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/policys/search`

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
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    Condition key-value pair.
  --condition.conditions.[N].name
    optional    string    body    Condition name.
  --condition.logics.[N]
    optional    array<string>    body    Condition name.
  --group_by.group_by_fields.[N]
    optional    array<string>    body    Aggregation fields.
  --group_by.group_by_hit.dest
    optional    string    body    Target field.
  --group_by.group_by_hit.source
    optional    string    body    Source field.
  --limit
    optional    integer    body    Number of records on each page.
  --offset
    optional    integer    body    Offset.
  --sort.[N].order
    optional    string    body    Ascending or descending order.
  --sort.[N].sort_by
    optional    string    body    Sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster SearchPolicy/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster SearchPolicy/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "logic_0"
        }
      ],
      "logics": [
        {}
      ]
    },
    "group_by": {
      "group_by_fields": [
        {}
      ],
      "group_by_hit": {
        "dest": "defense_policy_list",
        "source": "defense_policy_object"
      }
    },
    "limit": 10,
    "offset": 0,
    "sort": [
      {
        "order": "desc",
        "sort_by": "create_time"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster SearchPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Return code.
  data.[N]
    array<object>    Return data.
  message
    string    Response message.
  page
    integer    Page.
  request_id
    string    Request ID.
  size
    integer    Number of records on a page.
  success
    boolean    Success status.
  total
    integer    Total volume.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "aggs_data_objects": [
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "2.2.2.2",
          "create_time": "2025-10-14T14:55:48.691+08:00",
          "creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "a4b06b03-7971-402e-a330-b5e806d7ca10",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "7fa91ea0-d6e6-4718-9677-21bbc90750be",
            "defense_policy_name": "SecMaster_Group_IPv4_EGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T14:55:48.612+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "94aee09081c649cfa9eef5d25200ec50",
            "domain_name": "test_domain_name",
            "project_id": "3bb27e024693436da46b5f5aaf499060",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "61afc7ba-e2ee-4200-b725-8ca71955ebc4",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "EGRESS",
          "policy_task_id": "e5384393-95d8-4767-bec1-b9d83cd19bd7",
          "policy_task_name": "test_domain_name-VPC-20251014145548",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T14:55:52.648+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        },
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "2.2.2.2",
          "create_time": "2025-10-14T15:14:42.927+08:00",
          "creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "fb619dcd-30dc-4b00-beb7-db9f960a7bcd",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "c7caf237-c8cd-45cc-ba5d-2e8af3567878",
            "defense_policy_name": "SecMaster_Group_IPv4_EGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T15:14:42.861+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "8846a9979e464df3817056a9e8f70e53",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "c54198aa774c48eabb0ed1f018f2f2de",
            "domain_name": "DomainName",
            "project_id": "8846a9979e464df3817056a9e8f70e53",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "e08a7d0f-1e3f-4e2d-b19a-4051ad1061b3",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "EGRESS",
          "policy_task_id": "36e11d45-45a5-4ddf-8fd7-2899f18e96d4",
          "policy_task_name": "test_domain_name-VPC-20251014151442",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T15:14:46.363+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "2.2.2.2",
        "create_time": "2025-10-14T14:55:48.691Z+0800",
        "creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
        "creator_name": "test_domain_name",
        "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
        "defense_policy_list": [
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "a4b06b03-7971-402e-a330-b5e806d7ca10",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "7fa91ea0-d6e6-4718-9677-21bbc90750be",
            "defense_policy_name": "SecMaster_Group_IPv4_EGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T14:55:48.612+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "fb619dcd-30dc-4b00-beb7-db9f960a7bcd",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "c7caf237-c8cd-45cc-ba5d-2e8af3567878",
            "defense_policy_name": "SecMaster_Group_IPv4_EGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T15:14:42.861+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "8846a9979e464df3817056a9e8f70e53",
            "target_project_name": "RegionName"
          }
        ],
        "description": "",
        "domain_id": "94aee09081c649cfa9eef5d25200ec50",
        "domain_name": "test_domain_name",
        "environment": {
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "region_name": "RegionName",
          "vendor_type": "cloud"
        },
        "id": "61afc7ba-e2ee-4200-b725-8ca71955ebc4",
        "is_deleted": false,
        "labels": "",
        "modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
        "modifier_name": "test_domain_name",
        "policy_category": "BLOCK",
        "policy_direction": "EGRESS",
        "policy_task_id": "e5384393-95d8-4767-bec1-b9d83cd19bd7",
        "policy_task_name": "test_domain_name-VPC-20251014145548",
        "policy_type": {
          "category": "defense direction",
          "id": "4d67fe756fcefbf60337e5c8debdff6d",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-14T14:55:52.648Z+0800",
        "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
      },
      "format_version": 0,
      "id": "",
      "project_id": "",
      "version": 0,
      "workspace_id": ""
    },
    {
      "aggs_data_objects": [
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "20.25.10.14",
          "create_time": "2025-10-14T14:38:36.902+08:00",
          "creator_id": "fb520ccb7d94467588e4bf20f5191d77",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "88b8d048-4f83-3923-80de-d41178e53700",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "66cb0fe9-a567-4c09-9f2a-51918db3cc23",
            "defense_modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "7febc6f5-b9f6-4aa7-b0f5-ca7889e8187c",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "CFW",
            "defense_update_time": "2025-10-14T14:38:36.631+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "94aee09081c649cfa9eef5d25200ec50",
            "domain_name": "test_domain_name",
            "project_id": "3bb27e024693436da46b5f5aaf499060",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "90212f27-a0fb-4bf7-a7aa-97b73ef98421",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_task_id": "892b17e8-36fb-431e-92a3-2b65b43a3cb4",
          "policy_task_name": "test_domain_name-CFW-VPC-WAF-20251014143836",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T14:38:41.855+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        },
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "20.25.10.14",
          "create_time": "2025-10-14T14:38:36.902+08:00",
          "creator_id": "fb520ccb7d94467588e4bf20f5191d77",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "a0fe2ee5-d957-4e4a-a746-cf70dd1ddf30",
            "defense_modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "d5c257da-840c-4fa3-8245-b0881c9823e2",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T14:38:36.631+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "94aee09081c649cfa9eef5d25200ec50",
            "domain_name": "test_domain_name",
            "project_id": "3bb27e024693436da46b5f5aaf499060",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "6d87192b-86a9-44ac-bd5d-3aa28c027f8d",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_task_id": "892b17e8-36fb-431e-92a3-2b65b43a3cb4",
          "policy_task_name": "test_domain_name-CFW-VPC-WAF-20251014143836",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T14:38:40.431+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        },
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "20.25.10.14",
          "create_time": "2025-10-14T14:38:36.902+08:00",
          "creator_id": "fb520ccb7d94467588e4bf20f5191d77",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "034f0a01-0d90-36c9-a1a1-f87e9af23833",
            "defense_connection_name": "WAF",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "c412f52a-4f35-4da5-912c-5129acd6a844",
            "defense_modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "ab5a6a1c79c7408080ef88aaa8099f31",
            "defense_policy_name": "SecMaster_Ip_Group_BLOCK0",
            "defense_type": "WAF",
            "defense_update_time": "2025-10-14T14:38:36.631+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "94aee09081c649cfa9eef5d25200ec50",
            "domain_name": "test_domain_name",
            "project_id": "3bb27e024693436da46b5f5aaf499060",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "fc59ad0b-8418-42b0-a20e-db10263dcecc",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_task_id": "892b17e8-36fb-431e-92a3-2b65b43a3cb4",
          "policy_task_name": "test_domain_name-CFW-VPC-WAF-20251014143836",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T14:38:43.188+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "20.25.10.14",
        "create_time": "2025-10-14T14:38:36.902Z+0800",
        "creator_id": "fb520ccb7d94467588e4bf20f5191d77",
        "creator_name": "test_domain_name",
        "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
        "defense_policy_list": [
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "88b8d048-4f83-3923-80de-d41178e53700",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "66cb0fe9-a567-4c09-9f2a-51918db3cc23",
            "defense_modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "7febc6f5-b9f6-4aa7-b0f5-ca7889e8187c",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "CFW",
            "defense_update_time": "2025-10-14T14:38:36.631+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "a0fe2ee5-d957-4e4a-a746-cf70dd1ddf30",
            "defense_modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "d5c257da-840c-4fa3-8245-b0881c9823e2",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T14:38:36.631+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "034f0a01-0d90-36c9-a1a1-f87e9af23833",
            "defense_connection_name": "WAF",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "c412f52a-4f35-4da5-912c-5129acd6a844",
            "defense_modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "ab5a6a1c79c7408080ef88aaa8099f31",
            "defense_policy_name": "SecMaster_Ip_Group_BLOCK0",
            "defense_type": "WAF",
            "defense_update_time": "2025-10-14T14:38:36.631+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          }
        ],
        "description": "",
        "domain_id": "94aee09081c649cfa9eef5d25200ec50",
        "domain_name": "test_domain_name",
        "environment": {
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "region_name": "RegionName",
          "vendor_type": "cloud"
        },
        "id": "90212f27-a0fb-4bf7-a7aa-97b73ef98421",
        "is_deleted": false,
        "labels": "",
        "modifier_id": "fb520ccb7d94467588e4bf20f5191d77",
        "modifier_name": "test_domain_name",
        "policy_category": "BLOCK",
        "policy_direction": "INGRESS",
        "policy_task_id": "892b17e8-36fb-431e-92a3-2b65b43a3cb4",
        "policy_task_name": "test_domain_name-CFW-VPC-WAF-20251014143836",
        "policy_type": {
          "category": "defense direction",
          "id": "4d67fe756fcefbf60337e5c8debdff6d",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-14T14:38:41.855Z+0800",
        "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
      },
      "format_version": 0,
      "id": "",
      "project_id": "",
      "version": 0,
      "workspace_id": ""
    },
    {
      "aggs_data_objects": [
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "1.1.1.1",
          "create_time": "2025-10-14T14:20:36.338+08:00",
          "creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "88b8d048-4f83-3923-80de-d41178e53700",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "dccd5aa3-be3c-4839-9fa4-38d2fd70547e",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "7febc6f5-b9f6-4aa7-b0f5-ca7889e8187c",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "CFW",
            "defense_update_time": "2025-10-14T14:20:36.222+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "94aee09081c649cfa9eef5d25200ec50",
            "domain_name": "test_domain_name",
            "project_id": "3bb27e024693436da46b5f5aaf499060",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "4036391d-8e53-4c0c-a79f-7e272b3cb26c",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_task_id": "9d678c08-1622-43c6-91e4-1544dec0a027",
          "policy_task_name": "test_domain_name-CFW-20251014142036",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T14:20:40.411+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        },
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "1.1.1.1",
          "create_time": "2025-10-14T14:23:53.819+08:00",
          "creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "6e924a55-0fc2-47a0-9e23-f39f7cc3062a",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "d5c257da-840c-4fa3-8245-b0881c9823e2",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T14:23:53.708+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "94aee09081c649cfa9eef5d25200ec50",
            "domain_name": "test_domain_name",
            "project_id": "3bb27e024693436da46b5f5aaf499060",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "354ddb04-887e-44f2-b5b4-bb3a31019a22",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_task_id": "f5b13ebd-4f65-4a1b-b79f-d7da5a64c435",
          "policy_task_name": "test_domain_name-VPC-20251014142353",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T14:23:56.696+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        },
        {
          "block_age": {
            "is_block_ageing": false
          },
          "block_target": "1.1.1.1",
          "create_time": "2025-10-14T14:24:37.904+08:00",
          "creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "creator_name": "test_domain_name",
          "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
          "defense_policy_object": {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "034f0a01-0d90-36c9-a1a1-f87e9af23833",
            "defense_connection_name": "WAF",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "24ff4061-6614-4425-b553-c060615faf1b",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "ab5a6a1c79c7408080ef88aaa8099f31",
            "defense_policy_name": "SecMaster_Ip_Group_BLOCK0",
            "defense_type": "WAF",
            "defense_update_time": "2025-10-14T14:24:37.793+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          "description": "",
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "environment": {
            "domain_id": "94aee09081c649cfa9eef5d25200ec50",
            "domain_name": "test_domain_name",
            "project_id": "3bb27e024693436da46b5f5aaf499060",
            "region_id": "RegionId",
            "region_name": "RegionName",
            "vendor_type": "cloud"
          },
          "id": "6c34f1f8-f851-4fed-8f45-6eff1cfc35c8",
          "is_deleted": false,
          "labels": "",
          "modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
          "modifier_name": "test_domain_name",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_task_id": "a96c2b30-cb08-48ec-9f94-0e4d12c4cfaa",
          "policy_task_name": "test_domain_name-WAF-20251014142437",
          "policy_type": {
            "category": "defense direction",
            "id": "4d67fe756fcefbf60337e5c8debdff6d",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-14T14:24:49.920+08:00",
          "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "1.1.1.1",
        "create_time": "2025-10-14T14:20:36.338Z+0800",
        "creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
        "creator_name": "test_domain_name",
        "dataclass_id": "782353cb-e951-3f94-be8c-9ab0e140a137",
        "defense_policy_list": [
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "88b8d048-4f83-3923-80de-d41178e53700",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "dccd5aa3-be3c-4839-9fa4-38d2fd70547e",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "7febc6f5-b9f6-4aa7-b0f5-ca7889e8187c",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "CFW",
            "defense_update_time": "2025-10-14T14:20:36.222+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "4c1adb13-10a4-383d-8216-4f5714b6128c",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "6e924a55-0fc2-47a0-9e23-f39f7cc3062a",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "d5c257da-840c-4fa3-8245-b0881c9823e2",
            "defense_policy_name": "SecMaster_Group_IPv4_INGRESS_BLOCK0",
            "defense_type": "VPC",
            "defense_update_time": "2025-10-14T14:23:53.708+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          },
          {
            "defense_block_status": "SUCCESS",
            "defense_connection_id": "034f0a01-0d90-36c9-a1a1-f87e9af23833",
            "defense_connection_name": "WAF",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_id": "24ff4061-6614-4425-b553-c060615faf1b",
            "defense_modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_modifier_name": "test_domain_name",
            "defense_policy_id": "ab5a6a1c79c7408080ef88aaa8099f31",
            "defense_policy_name": "SecMaster_Ip_Group_BLOCK0",
            "defense_type": "WAF",
            "defense_update_time": "2025-10-14T14:24:37.793+08:00",
            "target_enterprise_id": "0",
            "target_enterprise_name": "default",
            "target_project_id": "3bb27e024693436da46b5f5aaf499060",
            "target_project_name": "RegionName"
          }
        ],
        "description": "",
        "domain_id": "94aee09081c649cfa9eef5d25200ec50",
        "domain_name": "test_domain_name",
        "environment": {
          "domain_id": "94aee09081c649cfa9eef5d25200ec50",
          "domain_name": "test_domain_name",
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "region_name": "RegionName",
          "vendor_type": "cloud"
        },
        "id": "4036391d-8e53-4c0c-a79f-7e272b3cb26c",
        "is_deleted": false,
        "labels": "",
        "modifier_id": "b6566bce94194f3d9dc6d397c72e40b2",
        "modifier_name": "test_domain_name",
        "policy_category": "BLOCK",
        "policy_direction": "INGRESS",
        "policy_task_id": "9d678c08-1622-43c6-91e4-1544dec0a027",
        "policy_task_name": "test_domain_name-CFW-20251014142036",
        "policy_type": {
          "category": "defense direction",
          "id": "4d67fe756fcefbf60337e5c8debdff6d",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-14T14:20:40.411Z+0800",
        "workspace_id": "ff631ed9-96ac-439f-880f-5de3ddd72cbb"
      },
      "format_version": 0,
      "id": "",
      "project_id": "",
      "version": 0,
      "workspace_id": ""
    }
  ],
  "message": "",
  "page": 0,
  "request_id": "",
  "size": 10,
  "success": true,
  "total": 3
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
