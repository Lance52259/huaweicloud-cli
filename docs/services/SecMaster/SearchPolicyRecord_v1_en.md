# SearchPolicyRecord

This API is used to query the task view list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/policy-records/search`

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

Run `hcloud SecMaster SearchPolicyRecord/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster SearchPolicyRecord/v1 --skeleton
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
hcloud SecMaster SearchPolicyRecord/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
          "block_target": "1.1.1.1",
          "create_time": "2025-10-25T08:57:10.887+08:00",
          "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
          "defense_policy": {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "84b273d3-47a8-3aba-bd00-7bdd1431d635",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "656e8099-9b72-4d10-b037-560e38d6fd12",
            "defense_type": "CFW",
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
          "id": "334b8f3b-7e1d-40de-9cac-9b7c147d5308",
          "is_deleted": false,
          "policy_automation": "AUTOMATION",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_id": "a2039fd4-245d-4197-a0fe-e64fe8ec79ab",
          "policy_task_id": "72855331-96cc-4879-8581-f6500515a67b",
          "policy_task_name": "test_domain_name-CFW-20251025085710",
          "policyrecord_type": {
            "category": "defense direction",
            "id": "bc9ea975de7aece562c6029918cdb8e5",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-25T08:57:14.413+08:00",
          "workflow_instance": {
            "workflow_instance_id": "35d4b47a-02d2-4a7c-8d94-740dabcd4152",
            "workflow_instance_name": "35d4b47a-02d2-4a7c-8d94-740dabcd4152",
            "workflow_instance_status": "FAILED"
          },
          "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "1.1.1.1",
        "create_time": "2025-10-25T08:57:10.887Z+0800",
        "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
        "defense_policy_list": [
          {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "84b273d3-47a8-3aba-bd00-7bdd1431d635",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "656e8099-9b72-4d10-b037-560e38d6fd12",
            "defense_type": "CFW",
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
        "id": "334b8f3b-7e1d-40de-9cac-9b7c147d5308",
        "is_deleted": false,
        "policy_automation": "AUTOMATION",
        "policy_category": "BLOCK",
        "policy_direction": "INGRESS",
        "policy_id": "a2039fd4-245d-4197-a0fe-e64fe8ec79ab",
        "policy_task_id": "72855331-96cc-4879-8581-f6500515a67b",
        "policy_task_name": "test_domain_name-CFW-20251025085710",
        "policyrecord_type": {
          "category": "defense direction",
          "id": "bc9ea975de7aece562c6029918cdb8e5",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-25T08:57:14.413Z+0800",
        "workflow_instance": {
          "workflow_instance_id": "35d4b47a-02d2-4a7c-8d94-740dabcd4152",
          "workflow_instance_name": "35d4b47a-02d2-4a7c-8d94-740dabcd4152",
          "workflow_instance_status": "FAILED"
        },
        "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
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
          "create_time": "2025-10-24T16:05:11.144+08:00",
          "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
          "defense_policy": {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "a960a6c5-bc71-3ca1-ab6d-2e85deca3fe3",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "04314618-d570-43ae-a631-e9b93db9df3d",
            "defense_type": "VPC",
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
          "id": "33339cdc-fa6a-422b-a124-3c3af4a4e769",
          "is_deleted": false,
          "policy_automation": "AUTOMATION",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_id": "e72ec3f2-6e51-4460-9d1a-53c1ff5cef99",
          "policy_task_id": "c390ff37-a378-4826-9811-2a00542932bb",
          "policy_task_name": "test_domain_name-VPC-20251024160511",
          "policyrecord_type": {
            "category": "defense direction",
            "id": "bc9ea975de7aece562c6029918cdb8e5",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-24T16:05:12.104+08:00",
          "workflow_instance": {
            "workflow_instance_id": "364a4f39-aca8-46a4-8969-d0573d40aa22",
            "workflow_instance_name": "364a4f39-aca8-46a4-8969-d0573d40aa22",
            "workflow_instance_status": "FAILED"
          },
          "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "1.1.1.1",
        "create_time": "2025-10-24T16:05:11.144Z+0800",
        "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
        "defense_policy_list": [
          {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "a960a6c5-bc71-3ca1-ab6d-2e85deca3fe3",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "04314618-d570-43ae-a631-e9b93db9df3d",
            "defense_type": "VPC",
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
        "id": "33339cdc-fa6a-422b-a124-3c3af4a4e769",
        "is_deleted": false,
        "policy_automation": "AUTOMATION",
        "policy_category": "BLOCK",
        "policy_direction": "INGRESS",
        "policy_id": "e72ec3f2-6e51-4460-9d1a-53c1ff5cef99",
        "policy_task_id": "c390ff37-a378-4826-9811-2a00542932bb",
        "policy_task_name": "test_domain_name-VPC-20251024160511",
        "policyrecord_type": {
          "category": "defense direction",
          "id": "bc9ea975de7aece562c6029918cdb8e5",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-24T16:05:12.104Z+0800",
        "workflow_instance": {
          "workflow_instance_id": "364a4f39-aca8-46a4-8969-d0573d40aa22",
          "workflow_instance_name": "364a4f39-aca8-46a4-8969-d0573d40aa22",
          "workflow_instance_status": "FAILED"
        },
        "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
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
          "create_time": "2025-10-24T16:01:34.700+08:00",
          "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
          "defense_policy": {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "a960a6c5-bc71-3ca1-ab6d-2e85deca3fe3",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "e7ce9bb0-4f6b-4cf0-8051-12687001d975",
            "defense_type": "VPC",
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
          "id": "0baaead4-6600-432f-9fb2-c2412e8afd9a",
          "is_deleted": false,
          "policy_automation": "AUTOMATION",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_id": "a2719ca7-8208-4366-959f-e93822ad97a4",
          "policy_task_id": "4c8fcde7-7114-417b-b203-2f3bdbe30d21",
          "policy_task_name": "test_domain_name-VPC-20251024160134",
          "policyrecord_type": {
            "category": "defense direction",
            "id": "bc9ea975de7aece562c6029918cdb8e5",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-24T16:04:49.710+08:00",
          "workflow_instance": {
            "workflow_instance_id": "3e40443d-6f28-431b-b63e-ee4aa14a74b4",
            "workflow_instance_name": "3e40443d-6f28-431b-b63e-ee4aa14a74b4",
            "workflow_instance_status": "FAILED"
          },
          "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "1.1.1.1",
        "create_time": "2025-10-24T16:01:34.700Z+0800",
        "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
        "defense_policy_list": [
          {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "a960a6c5-bc71-3ca1-ab6d-2e85deca3fe3",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "e7ce9bb0-4f6b-4cf0-8051-12687001d975",
            "defense_type": "VPC",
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
        "id": "0baaead4-6600-432f-9fb2-c2412e8afd9a",
        "is_deleted": false,
        "policy_automation": "AUTOMATION",
        "policy_category": "BLOCK",
        "policy_direction": "INGRESS",
        "policy_id": "a2719ca7-8208-4366-959f-e93822ad97a4",
        "policy_task_id": "4c8fcde7-7114-417b-b203-2f3bdbe30d21",
        "policy_task_name": "test_domain_name-VPC-20251024160134",
        "policyrecord_type": {
          "category": "defense direction",
          "id": "bc9ea975de7aece562c6029918cdb8e5",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-24T16:04:49.710Z+0800",
        "workflow_instance": {
          "workflow_instance_id": "3e40443d-6f28-431b-b63e-ee4aa14a74b4",
          "workflow_instance_name": "3e40443d-6f28-431b-b63e-ee4aa14a74b4",
          "workflow_instance_status": "FAILED"
        },
        "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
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
          "create_time": "2025-10-24T15:47:58.450+08:00",
          "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
          "defense_policy": {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "a960a6c5-bc71-3ca1-ab6d-2e85deca3fe3",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "f9b34f4f-8937-4047-b76a-38f546e3aa7c",
            "defense_type": "VPC",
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
          "id": "5132c3f5-acc0-4e28-bd86-ae180353e0d0",
          "is_deleted": false,
          "policy_automation": "AUTOMATION",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_id": "a33a2f59-ffb0-424a-a239-6cf611c2c929",
          "policy_task_id": "d7c5d274-9289-45de-9fde-46444b641114",
          "policy_task_name": "test_domain_name-VPC-20251024154758",
          "policyrecord_type": {
            "category": "defense direction",
            "id": "bc9ea975de7aece562c6029918cdb8e5",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-24T15:47:59.440+08:00",
          "workflow_instance": {
            "workflow_instance_id": "b64fc709-cc33-4c39-9dee-caec37f21b19",
            "workflow_instance_name": "b64fc709-cc33-4c39-9dee-caec37f21b19",
            "workflow_instance_status": "FAILED"
          },
          "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "1.1.1.1",
        "create_time": "2025-10-24T15:47:58.450Z+0800",
        "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
        "defense_policy_list": [
          {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "a960a6c5-bc71-3ca1-ab6d-2e85deca3fe3",
            "defense_connection_name": "VPC",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "f9b34f4f-8937-4047-b76a-38f546e3aa7c",
            "defense_type": "VPC",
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
        "id": "5132c3f5-acc0-4e28-bd86-ae180353e0d0",
        "is_deleted": false,
        "policy_automation": "AUTOMATION",
        "policy_category": "BLOCK",
        "policy_direction": "INGRESS",
        "policy_id": "a33a2f59-ffb0-424a-a239-6cf611c2c929",
        "policy_task_id": "d7c5d274-9289-45de-9fde-46444b641114",
        "policy_task_name": "test_domain_name-VPC-20251024154758",
        "policyrecord_type": {
          "category": "defense direction",
          "id": "bc9ea975de7aece562c6029918cdb8e5",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-24T15:47:59.440Z+0800",
        "workflow_instance": {
          "workflow_instance_id": "b64fc709-cc33-4c39-9dee-caec37f21b19",
          "workflow_instance_name": "b64fc709-cc33-4c39-9dee-caec37f21b19",
          "workflow_instance_status": "FAILED"
        },
        "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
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
          "create_time": "2025-10-22T20:18:52.701+08:00",
          "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
          "defense_policy": {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "84b273d3-47a8-3aba-bd00-7bdd1431d635",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "a76ab1ab-faf8-43d6-953c-6bde4d19f6dc",
            "defense_type": "CFW",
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
          "id": "1ea4045a-4540-4e29-ac41-612d4842e4a0",
          "is_deleted": false,
          "policy_automation": "AUTOMATION",
          "policy_category": "BLOCK",
          "policy_direction": "INGRESS",
          "policy_id": "41eb9024-1fa2-4e43-9721-e09ec426ce00",
          "policy_task_id": "45aa650b-b32c-42ab-acf4-4d156420dff7",
          "policy_task_name": "test_domain_name-CFW-20251022201852",
          "policyrecord_type": {
            "category": "defense direction",
            "id": "bc9ea975de7aece562c6029918cdb8e5",
            "policy_type": "Source Ip"
          },
          "project_id": "3bb27e024693436da46b5f5aaf499060",
          "region_id": "RegionId",
          "trigger_flag": true,
          "update_time": "2025-10-22T20:18:55.071+08:00",
          "workflow_instance": {
            "workflow_instance_id": "1eee9e32-57ea-42fc-973c-6b8d71c62c00",
            "workflow_instance_name": "1eee9e32-57ea-42fc-973c-6b8d71c62c00",
            "workflow_instance_status": "FAILED"
          },
          "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
        }
      ],
      "data_object": {
        "block_age": {
          "is_block_ageing": false
        },
        "block_target": "1.1.1.1",
        "create_time": "2025-10-22T20:18:52.701Z+0800",
        "dataclass_id": "a110ef4d-b406-3526-a569-745029cc082f",
        "defense_policy_list": [
          {
            "defense_block_action": "BLOCK",
            "defense_block_status": "FAILURE",
            "defense_connection_id": "84b273d3-47a8-3aba-bd00-7bdd1431d635",
            "defense_connection_name": "CFW",
            "defense_connection_region_id": "RegionId",
            "defense_connection_region_name": "RegionName",
            "defense_creator_id": "b6566bce94194f3d9dc6d397c72e40b2",
            "defense_creator_name": "test_domain_name",
            "defense_failure_description": "Failed to execute the workflow.",
            "defense_id": "a76ab1ab-faf8-43d6-953c-6bde4d19f6dc",
            "defense_type": "CFW",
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
        "id": "1ea4045a-4540-4e29-ac41-612d4842e4a0",
        "is_deleted": false,
        "policy_automation": "AUTOMATION",
        "policy_category": "BLOCK",
        "policy_direction": "INGRESS",
        "policy_id": "41eb9024-1fa2-4e43-9721-e09ec426ce00",
        "policy_task_id": "45aa650b-b32c-42ab-acf4-4d156420dff7",
        "policy_task_name": "test_domain_name-CFW-20251022201852",
        "policyrecord_type": {
          "category": "defense direction",
          "id": "bc9ea975de7aece562c6029918cdb8e5",
          "policy_type": "Source Ip"
        },
        "project_id": "3bb27e024693436da46b5f5aaf499060",
        "region_id": "RegionId",
        "trigger_flag": true,
        "update_time": "2025-10-22T20:18:55.071Z+0800",
        "workflow_instance": {
          "workflow_instance_id": "1eee9e32-57ea-42fc-973c-6b8d71c62c00",
          "workflow_instance_name": "1eee9e32-57ea-42fc-973c-6b8d71c62c00",
          "workflow_instance_status": "FAILED"
        },
        "workspace_id": "42713b38-d753-4365-8b4a-50d179e15747"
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
  "total": 5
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
