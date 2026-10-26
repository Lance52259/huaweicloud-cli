# ListApprovalProcesses

Query approval Process List

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/approval/v3.0/processes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --callBackVerifyHostInfo
    optional    string    query    Peer Address in the Process Interconnection Scenario.
  --category
    optional    string    query    Process category. The options are as follows, all, service, application and quota.
  --extenal
    optional    string    query    Indicates the type of the approval process. The value can be 1 stands for extenal approval process , and value 0 stands for approval process that handle in current system.
  --filter
    optional    string    query    Indicates the name of the filter. The value can contain 1 to 128 characters. The filter name can only be quota, indicating that data is filtered to get quota approval data.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --model_id
    optional    string    query    Model ID.
  --name
    optional    string    query    Indicates the name of the process that you search for.
  --process_type
    optional    string    query    Process type. The value system indicates that the process is a simplified process. The value custom indicates that the process is a custom process. The value external indicates that the process is an external process. The value externalMo indicates that the process is an external manageone process. The value externalCustom indicates that the process is an external custom process. The value internalAndExternalCustom indicates that the process is an external custom process or a internal process.
  --search_key
    optional    string    query    Key for fuzzy search. The value contains 1 to 128 characters.
  --sort_dir
    optional    string    query    Indicates the sorting direction. Value asc indicates the ascending direction. Value desc indicates the descending direction.
  --sort_key
    optional    string    query    Indicates the sorting field.
  --start
    optional    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 1000000.The default value is 0.
  --status
    optional    string    query    Indicates the status of the approval process. The value can contain 1 to 36 characters. The value can be Draft, Unpublished, or Published.
  --type
    optional    string    query    New process type filtering parameter. The options are system (system process), tenant (tenant process), and external (external process).
  --user_name
    optional    string    query    Indicates the name of the user who creates the approval process. The value can contain 1 to 128 characters.
  --vdc_id
    optional    string    query    Indicates the ID of the VDC that you search for.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListApprovalProcesses --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApprovalProcesses --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "callBackVerifyHostInfo": "value",
    "category": "value",
    "extenal": "value",
    "filter": "value",
    "limit": "value",
    "model_id": "value",
    "name": "value",
    "process_type": "value",
    "search_key": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "status": "value",
    "type": "value",
    "user_name": "value",
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListApprovalProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "processes": [
    {
      "create_time": "2018-03-21 12:57:19",
      "description": null,
      "id": "14d451a5-7d98-4c68-b3cd-fc0a6928dc66",
      "level": 3,
      "model_id": "",
      "name": "approval_1",
      "process_step_users": [
        {
          "process_step_id": "06f3e1b0-1859-4274-b812-6d545f125915",
          "step_id": 1,
          "step_users_name": "u_2_szg",
          "vdc_id": "9e5466b0-5f89-44c3-b3d8-7cea3e637503",
          "vdc_name": "vdc_2_hkp"
        },
        {
          "process_step_id": "81ae016c-f3a7-4a45-86c0-83b43378a8b9",
          "step_id": 2,
          "step_users_name": "u_1_gyy",
          "vdc_id": "c5abbf3b-40c9-4bfb-9026-b148ef39482d",
          "vdc_name": "vdc_hkp"
        },
        {
          "process_step_id": "bc359ee4-8597-4066-941d-5ad36d944e52",
          "step_id": 3,
          "step_users_name": "v_u_2_a",
          "vdc_id": "9e5466b0-5f89-44c3-b3d8-7cea3e637503",
          "vdc_name": "vdc_2_hkp"
        }
      ],
      "process_type": "system",
      "status": "published",
      "third_process_id": null,
      "third_system_id": null,
      "update_time": "2018-03-21 12:57:19",
      "user_id": "ac2cd6272ae44c39b183547ec6df745f",
      "user_name": "v_u_2_a",
      "vdc_id": "9e5466b0-5f89-44c3-b3d8-7cea3e637503"
    },
    {
      "create_time": "2018-03-20 06:34:14",
      "description": "Test123",
      "id": "31737c7d-8fde-4c6b-9719-2460b15647bc",
      "level": 1,
      "model_id": "f4648e1e-8fdd-4f0b-bd34-35bd31b94613",
      "name": "Test123",
      "process_step_users": [],
      "process_type": "custom",
      "status": "published",
      "third_process_id": null,
      "third_system_id": null,
      "update_time": "2018-03-20 06:34:14",
      "user_id": "298fa0f04cb743fba0544e9e91769be7",
      "user_name": "hkp_test",
      "vdc_id": "0"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
