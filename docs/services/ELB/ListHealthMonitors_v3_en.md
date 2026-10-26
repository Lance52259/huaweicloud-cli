# ListHealthMonitors

This API is used to query all health checks.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/healthmonitors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies the administrative status of the health check.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: The health check function is enabled.
    - **false**: The health check function is disabled.
    
    **Default value**: N/A
  --delay
    optional    array<integer>    query    **Definition**: Specifies the interval between health checks, in seconds.
    
    Multiple intervals can be used for query in the format of *delay=xxx&delay=xxx*.
    
    **Constraints**: N/A
    
    **Range**: **1** to **50**
    
    **Default value**: N/A
  --domain_name
    optional    array<string>    query    **Definition**: Specifies the domain name to which HTTP requests are sent during the health check. 
    
    Multiple domain names can be used for query in the format of *domain_name=xxx&domain_name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of: *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:healthmonitors:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:healthmonitors:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --expected_codes
    optional    array<string>    query    **Definition**: Specifies the expected HTTP status code.
    
    Multiple status codes can be used for query in the format of *expected_codes=xxx&expected_codes=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204
    
    **Default value**: N/A
  --http_method
    optional    array<string>    query    **Definition**: Specifies the HTTP method.
    Multiple methods can be used for query in the format of *http_method=xxx&http_method=xxx*.
    
    
    **Constraints**: N/A
    
    **Range**: **GET**, **HEAD**, or **POST**
    
    **Default value**: N/A
  --id
    optional    array<string>    query    **Definition**: Specifies the health check ID.
    
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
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
  --max_retries
    optional    array<integer>    query    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **OFFLINE** to **ONLINE**. 
    
    Multiple values can be used for query in the format of *max_retries=xxx&max_retries=xxx*.
    
    **Constraints**: N/A
    
    **Range**: **1** to **10**
    
    **Default value**: N/A
  --max_retries_down
    optional    array<integer>    query    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. 
    
    Multiple values can be used for query in the format of *max_retries_down=xxx&max_retries_down=xxx*.
    
    **Constraints**: N/A
    
    **Range**: **1** to **10**
    
    **Default value**: N/A
  --monitor_port
    optional    array<integer>    query    **Definition**: Specifies the port used for the health check.
    
    Multiple ports can be used for query in the format of *monitor_port=xxx&monitor_port=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the health check name.
    
    Multiple names can be used for query in the format of *name=xxx&name=xxx*.
    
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
  --timeout
    optional    integer    query    **Definition**: Specifies the maximum time required for waiting for a response from the health check, in seconds.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --type
    optional    array<string>    query    **Definition**: Specifies the health check protocol.
    
    Multiple protocols can be used for query in the format of *type=xxx&type=xxx*.
    
    **Constraints**: N/A
    
    **Range**: **TCP**, **UDP_CONNECT**, **HTTP**, **HTTPS**, **TLS**[, **GRPCS**](tag:not_open), or **GRPC**
    
    **Default value**: N/A
  --url_path
    optional    array<string>    query    **Definition**: Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**.
    Multiple paths can be used for query in the format of *url_path=xxx&url_path=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListHealthMonitors/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListHealthMonitors/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "delay": [
      "value1"
    ],
    "domain_name": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "expected_codes": [
      "value1"
    ],
    "http_method": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "max_retries": [
      "value1"
    ],
    "max_retries_down": [
      "value1"
    ],
    "monitor_port": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "timeout": 1,
    "type": [
      "value1"
    ],
    "url_path": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListHealthMonitors/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  healthmonitors.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the health check.
    
    **Range**:
    - **true**: The health check function is enabled.
    - **false**: The health check function is disabled.
  healthmonitors.[N].delay
    integer    **Definition**: Specifies the interval between health checks, in seconds.
    
    **Range**: **1** to **50**
  healthmonitors.[N].domain_name
    string    **Definition**: Specifies the domain name that HTTP requests are sent to during the health check.
    
    **Range**: The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
  healthmonitors.[N].expected_codes
    string    **Definition**: Specifies the expected HTTP status code.
    
    **Range**:
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204
  healthmonitors.[N].http_method
    string    **Definition**: Specifies the HTTP method.
    
    **Range**: **GET**, **HEAD**, or **POST**
  healthmonitors.[N].id
    string    Specifies the health check ID.
    
    **Default value**: N/A
  healthmonitors.[N].max_retries
    integer    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **OFFLINE** to **ONLINE**. 
    
    **Range**: **1** to **10**
  healthmonitors.[N].max_retries_down
    integer    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. 
    
    **Range**: **1** to **10**
  healthmonitors.[N].monitor_port
    integer    **Definition**: Specifies the health check port.
    
    **Range**: 1 to 65535, or **null** (the port of a backend server will be used by default).
  healthmonitors.[N].name
    string    **Definition**: Specifies the health check name.
    
    **Range**: N/A
  healthmonitors.[N].pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  healthmonitors.[N].project_id
    string    **Definition**: Specifies the project ID.
    
    **Range**: N/A
  healthmonitors.[N].timeout
    integer    **Definition**: Specifies the maximum time required for waiting for a response from the health check, in seconds.
    
    **Range**: N/A
  healthmonitors.[N].type
    string    **Definition**: Specifies the health check protocol.
    
    **Range**: The value can be **TCP**, **UDP_CONNECT**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**. **UDP_CONNECT** indicates the UDP protocol.
  healthmonitors.[N].url_path
    string    **Definition**: Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**. 
    
    **Range**: The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.
  healthmonitors.[N].created_at
    string    **Definition**: Specifies the creation time. 
    
    **Range**: The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  healthmonitors.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "healthmonitors": [
    {
      "admin_state_up": true,
      "created_at": "2024-08-08T09:00:34Z",
      "delay": 1,
      "domain_name": null,
      "expected_codes": "200",
      "http_method": "HEAD",
      "id": "00b42a6a-0a16-47af-be4e-dc821fc316a3",
      "max_retries": 1,
      "max_retries_down": 1,
      "monitor_port": null,
      "name": "my-healthmonitor-1",
      "pools": [
        {
          "id": "c73600be-e3af-4d9f-bec2-f7c4ccf84b33"
        }
      ],
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "timeout": 1,
      "type": "HTTP",
      "updated_at": "2024-08-08T09:00:34Z",
      "url_path": "/"
    },
    {
      "admin_state_up": true,
      "created_at": "2024-11-07T13:35:18Z",
      "delay": 5,
      "domain_name": null,
      "expected_codes": "200",
      "http_method": "GET",
      "id": "00d4e6b4-587a-479a-a8ab-662b51f70170",
      "max_retries": 3,
      "max_retries_down": 3,
      "monitor_port": null,
      "name": "my-healthmonitor-2",
      "pools": [
        {
          "id": "e74c1541-e1d5-497c-9af3-3166202ed3f1"
        }
      ],
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "timeout": 3,
      "type": "TCP",
      "updated_at": "2024-11-07T13:35:18Z",
      "url_path": "/"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "00d4e6b4-587a-479a-a8ab-662b51f70170",
    "previous_marker": "00b42a6a-0a16-47af-be4e-dc821fc316a3"
  },
  "request_id": "306b2ed05d05341a2157906d60c06718"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
