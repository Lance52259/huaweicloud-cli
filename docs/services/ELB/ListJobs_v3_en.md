# ListJobs

This API is used to query the asynchronous tasks like copying or upgrading load balancers.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --begin_time
    optional    string    query    **Definition**: Specifies the time when the task started, in the format of *yyyy-MM-dd'T'HH:mm:ss*. The tasks that started on or after the specified time will be returned.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --error_code
    optional    string    query    **Definition**: Specifies the task error code.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --job_id
    optional    string    query    **Definition**: Specifies the task ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --job_type
    optional    string    query    **Definition**: Specifies the task type.
    **Constraints**: N/A
    **Range**:
    - **cloneLoadbalancer**: load balancer copy task
    - **cloneListener**: listener copy task
    - **batchCreateV2Loadbalancer**: shared load balancer batch creation task
    - **batchCreateV3Loadbalancer**: dedicated load balancer batch creation task
    - **batchDeleteLoadbalancer**: load balancer batch deletion task
    - **batchDeleteListener**: listener batch deletion task
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --page_reverse
    optional    boolean    query    **Definition**: Specifies whether to use reverse query.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If **page_reverse** is set to **true** and you want to query the resources on the previous page, set the value of **marker** to the value of **previous_marker**.
    
    **Range**:
    + **true**: Query resources on the previous page.
    + **false**: Query resources on the next page.
    
    **Default value**: **false**
  --resource_id
    optional    string    query    **Definition**: Specifies the resource ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --status
    optional    string    query    **Definition**: Specifies the task status.
    **Constraints**: N/A
    **Range**:
    - **INIT**: initial state
    - **RUNNING**: The task is being processed.
    - **FAIL**: The task failed.
    - **SUCCESS**: The task succeeded.
    - **ROLLBACKING**: The task is being rolled back.
    - **COMPLETE**: The task is complete.
    - **ROLLBACK_FAIL**: The rollback failed.
    - **CANCEL**: The task is canceled.
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListJobs/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListJobs/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "error_code": "value",
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "resource_id": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListJobs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N]
    array<string>    **Definition**: Specifies the information about the asynchronous tasks such as copy tasks.
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "begin_time": "2024-03-23T08:20:42Z",
      "end_time": "2024-03-23T08:49:11Z",
      "error_code": "",
      "error_msg": "",
      "job_id": "ef6da45b-35d9-4c18-8c35-0b80d94ab9e6",
      "job_type": "UPGRADE",
      "project_id": "7b7705dce1e847b08b3b16dda67fec24",
      "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
      "status": "COMPLETE",
      "sub_jobs": [
        {
          "begin_time": "2024-03-23T08:47:11Z",
          "end_time": "2024-03-23T08:47:11Z",
          "entities": [
            {
              "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
              "resource_type": "loadbalancer"
            }
          ],
          "error_code": "",
          "error_msg": "",
          "job_id": "481a5ab3-b3ff-46fa-b074-d3b8e09ab9cb",
          "job_type": "UPGRADE_TRAFFIC_SWITCH",
          "project_id": "7b7705dce1e847b08b3b16dda67fec24",
          "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
          "status": "SUCCESS"
        },
        {
          "begin_time": "2024-03-23T08:20:42Z",
          "end_time": "2024-03-23T08:46:44Z",
          "entities": [
            {
              "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
              "resource_type": "loadbalancer"
            }
          ],
          "error_code": "",
          "error_msg": "",
          "job_id": "c4cf4e5b-fa53-427d-ad43-497e7a876c2e",
          "job_type": "UPGRADE_INIT",
          "project_id": "7b7705dce1e847b08b3b16dda67fec24",
          "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
          "status": "SUCCESS"
        },
        {
          "begin_time": "2024-03-23T08:49:11Z",
          "end_time": "2024-03-23T08:49:11Z",
          "entities": [
            {
              "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
              "resource_type": "loadbalancer"
            }
          ],
          "error_code": "",
          "error_msg": "",
          "job_id": "ee56e027-5d52-4bd9-abba-9821a742a466",
          "job_type": "UPGRADE_COMPLETE",
          "project_id": "7b7705dce1e847b08b3b16dda67fec24",
          "resource_id": "9f5b432c-987e-4777-a1bc-6642be4b2b50",
          "status": "SUCCESS"
        }
      ]
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "ef6da45b-35d9-4c18-8c35-0b80d94ab9e6"
  },
  "request_id": "029f8cca-4d92-4b3e-9370-b36d382f969b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
