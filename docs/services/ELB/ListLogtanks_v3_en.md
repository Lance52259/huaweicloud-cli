# ListLogtanks

This API is used to query logs.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/logtanks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of: *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:logtanks:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:logtanks:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **Definition**: Specifies the ID of the log tank.
    
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --loadbalancer_id
    optional    array<string>    query    **Definition**: Specifies the ID of the load balancer.
    
    Multiple IDs can be used for query in the format of *loadbalancer_id=xxx&loadbalancer_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --log_group_id
    optional    array<string>    query    **Definition**: Specifies the log group ID.
    
    Multiple IDs can be used for query in the format of *log_group_id=xxx&log_group_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --log_topic_id
    optional    array<string>    query    **Definition**: Specifies the log topic ID.
    
    Multiple IDs can be used for query in the format of *log_topic_id=xxx&log_topic_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListLogtanks/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListLogtanks/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_id": [
      "value1"
    ],
    "log_group_id": [
      "value1"
    ],
    "log_topic_id": [
      "value1"
    ],
    "marker": "value",
    "page_reverse": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListLogtanks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  logtanks.[N].id
    string    **Definition**: Specifies the log ID.
    
    **Range**: N/A
  logtanks.[N].project_id
    string    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
  logtanks.[N].loadbalancer_id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  logtanks.[N].log_group_id
    string    **Definition**: Specifies the log group ID.
    
    **Range**: N/A
  logtanks.[N].log_topic_id
    string    **Definition**: Specifies the log topic ID.
    
    **Range**: N/A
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
  "logtanks": [
    {
      "id": "281e8768-94f9-45e9-9f3d-9fe2a122ad67",
      "loadbalancer_id": "995b98d7-6010-4502-a91a-756f399088f8",
      "log_group_id": "7733882e-f7fa-4fb0-a460-0605c48a2280",
      "log_topic_id": "5b9b8370-a1fc-4c59-a509-483a673c8a94",
      "project_id": "060576798a80d5762fafc01a9b5eedc7"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "281e8768-94f9-45e9-9f3d-9fe2a122ad67",
    "previous_marker": "281e8768-94f9-45e9-9f3d-9fe2a122ad67"
  },
  "request_id": "5b43d31cd5217ffca57c2c4177e1b1ee"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
