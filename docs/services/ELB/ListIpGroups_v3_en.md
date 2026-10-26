# ListIpGroups

This API is used to query IP address groups.
[This function is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/ipgroups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    **Definition**: Provides supplementary information about an IP address group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of:
    *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:ipgroups:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:ipgroups:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **Definition**: Specifies the ID of an IP address group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --ip_list
    optional    array<string>    query    **Definition**: Specifies one or more IP entries for querying IP address groups. If you enter multiple IP entries, the system searches for all IP address groups containing any of the IP entries.
    Note: All IP addresses, CIDR blocks, and IP address ranges are searched using exact matches. For example, if an IP address group has the IP address range 127.0.0.1-127.0.0.10, you need to set **ip_list** to **127.0.0.1-127.0.0.10**.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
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
  --name
    optional    array<string>    query    **Definition**: Specifies the name of an IP address group.
    
    **Constraints**: N/A
    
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

Run `hcloud ELB ListIpGroups/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListIpGroups/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_list": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListIpGroups/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ipgroups.[N].id
    string    **Definition**: Specifies the ID of an IP address group.
    
    **Range**: N/A
  ipgroups.[N].name
    string    **Definition**: Specifies the name of an IP address group.
    
    **Range**: N/A
  ipgroups.[N].description
    string    **Definition**: Provides supplementary information about an IP address group.
    
    **Range**: N/A
  ipgroups.[N].ip_list.[N].ip
    string    **Definition**: Specifies the IP entries in the IP address group.
    
    **Range**: Each IP address range must be in the format of *ip*-*ip*, for example, 192.168.1.2-192.168.2.253 or 2001:0DB8:02de::0e12-2001:0DB8:02de::0e13. The end IP address must be greater than the start IP address.
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  ipgroups.[N].ip_list.[N].description
    string    **Definition**: Provides remarks about the IP address group.
    
    **Range**: 0 to 255 characters.
  ipgroups.[N].listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  ipgroups.[N].project_id
    string    **Definition**: Specifies the project ID of the IP address group.
    
    **Range**: N/A
  ipgroups.[N].enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  ipgroups.[N].created_at
    string    **Definition**: Specifies the time when the IP address group was created.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  ipgroups.[N].updated_at
    string    **Definition**: Specifies the time when the IP address group was updated.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ipgroups": [
    {
      "created_at": "2018-01-16T03:19:16",
      "description": "",
      "id": "8722e0e0-9cc9-4490-9660-8c9a5732fbb0",
      "ip_list": [
        {
          "description": "",
          "ip": "192.168.1.123"
        },
        {
          "description": "test_ip",
          "ip": "192.168.3.0/24"
        }
      ],
      "listeners": [
        {
          "id": "88f9c079-29cb-435a-b98f-0c5c0b90c2bd"
        },
        {
          "id": "2f4c9644-d5d2-4cf8-a3c0-944239a4f58c"
        }
      ],
      "name": "test_ipg",
      "project_id": "45977fa2dbd7482098dd68d0d8970117",
      "updated_at": "2018-01-16T03:19:16"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "1d321f77-bc7b-45d3-9cfe-d7c0b65a3620"
  },
  "request_id": "8d9f423c-8766-4b6a-9952-275a88ac1ce3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
