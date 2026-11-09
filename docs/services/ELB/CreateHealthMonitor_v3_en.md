# CreateHealthMonitor

This API is used to configure a health check.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/healthmonitors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --healthmonitor.delay
    required    integer    body    **Definition**: Specifies the interval between health checks, in seconds.
    
    **Constraints**: N/A
    
    **Range**: **1** to **50**
    
    **Default value**: N/A
  --healthmonitor.max_retries
    required    integer    body    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **OFFLINE** to **ONLINE**. 
    
    **Constraints**: N/A
    
    **Range**: **1** to **10**
    
    **Default value**: N/A
  --healthmonitor.pool_id
    required    string    body    **Definition**: Specifies the ID of the backend server group for which the health check is configured.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --healthmonitor.timeout
    required    integer    body    **Definition**: Specifies the maximum time required for waiting for a response from the health check, in seconds. It is recommended that you set the value less than that of parameter **delay**.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --healthmonitor.type
    required    string    body    **Definition**: Specifies the health check protocol.
    
    **Constraints**:
    + If the protocol of the backend server is QUIC, the value can only be **UDP_CONNECT**.
    
    + If the protocol of the backend server is UDP, the value can only be **UDP_CONNECT**.
    
    + If the protocol of the backend server is TCP, the value can only be **TCP**, **HTTP**, or **HTTPS**.
    
    + If the protocol of the backend server is IP, the value can only be **TCP**, **HTTP**, or **HTTPS**.
    
    + If the protocol of the backend server is HTTP, the value can only be **TCP**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**.
    
    + If the protocol of the backend server is HTTPS, the value can only be **TCP**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**.
    
    + If the protocol of the backend server is GRPC, the value can only be **TCP**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**.
    
    + If the protocol of the backend server is GRPCS, the value can only be **TCP**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**.
    
    + If the protocol of the backend server is TLS, the value can only be **TCP**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**.
    
    **Range**: The value can be **TCP**, **UDP_CONNECT**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**.  **UDP_CONNECT** indicates the UDP protocol.
    
    **Default value**: N/A
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  --healthmonitor.admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the health check.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: The health check function is enabled.
    - **false**: The health check function is disabled.
    
    **Default value**: **true**
  --healthmonitor.domain_name
    optional    string    body    **Definition**: Specifies the domain name that HTTP requests are sent to during the health check.
    
    **Constraints**: This parameter is available only when **type** is set to **HTTP** or **HTTPS**.
    
    **Range**: The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
    
    
    **Default value**: The value is left blank by default, indicating that the virtual IP address of the load balancer is used as the destination address of HTTP requests.
  --healthmonitor.expected_codes
    optional    string    body    **Definition**: Specifies the expected HTTP status code.
    
    **Constraints**: This parameter will take effect only when **type** is set to **HTTP**, **HTTPS** or **GRPC**.
    
    **Range**:
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204
    
    **Default value**: If **type** is set to **GRPC**, the default value is **0**. If **type** is set to other protocols, the default value is **200**.
  --healthmonitor.http_method
    optional    string    body    **Definition**: Specifies the HTTP method.
    
    **Constraints**: This parameter is available when **type** is set to **HTTP** or **HTTPS**.
    
    **Range**: **GET**, **HEAD**, or **POST**
    
    **Default value**: **GET**
  --healthmonitor.max_retries_down
    optional    integer    body    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. 
    
    **Constraints**: N/A
    
    **Range**: **1** to **10**
    
    **Default value**: N/A
  --healthmonitor.monitor_port
    optional    integer    body    **Definition**: Specifies the health check port.
    
    **Constraints**:
    - This parameter is required if **any_port_enable** is set to **true** for the backend server group. 
    - If the backend server group protocol is IP, **monitor_port** cannot be **0**.
    
    **Range**: 1 to 65535, or **null** (the port of a backend server will be used by default).
    
    **Default value**: **null**
  --healthmonitor.name
    optional    string    body    **Definition**: Specifies the health check name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --healthmonitor.project_id
    optional    string    body    Specifies the project ID of the health check.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --healthmonitor.url_path
    optional    string    body    **Definition**: Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**. 
    
    **Constraints**: This parameter is available only when **type** is set to **HTTP** or **HTTPS**.
    
    **Range**: The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateHealthMonitor/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateHealthMonitor/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "healthmonitor": {
      "admin_state_up": true,
      "delay": 0,
      "domain_name": "string",
      "expected_codes": "string",
      "http_method": "string",
      "max_retries": 0,
      "max_retries_down": 0,
      "monitor_port": 0,
      "name": "string",
      "pool_id": "string",
      "project_id": "string",
      "timeout": 0,
      "type": "string",
      "url_path": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateHealthMonitor/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  healthmonitor.admin_state_up
    boolean    **Definition**: Specifies the administrative status of the health check.
    
    **Range**:
    - **true**: The health check function is enabled.
    - **false**: The health check function is disabled.
  healthmonitor.delay
    integer    **Definition**: Specifies the interval between health checks, in seconds.
    
    **Range**: **1** to **50**
  healthmonitor.domain_name
    string    **Definition**: Specifies the domain name that HTTP requests are sent to during the health check.
    
    **Range**: The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
  healthmonitor.expected_codes
    string    **Definition**: Specifies the expected HTTP status code.
    
    **Range**:
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204
  healthmonitor.http_method
    string    **Definition**: Specifies the HTTP method.
    
    **Range**: **GET**, **HEAD**, or **POST**
  healthmonitor.id
    string    Specifies the health check ID.
    
    **Default value**: N/A
  healthmonitor.max_retries
    integer    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **OFFLINE** to **ONLINE**. 
    
    **Range**: **1** to **10**
  healthmonitor.max_retries_down
    integer    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. 
    
    **Range**: **1** to **10**
  healthmonitor.monitor_port
    integer    **Definition**: Specifies the health check port.
    
    **Range**: 1 to 65535, or **null** (the port of a backend server will be used by default).
  healthmonitor.name
    string    **Definition**: Specifies the health check name.
    
    **Range**: N/A
  healthmonitor.pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  healthmonitor.project_id
    string    **Definition**: Specifies the project ID.
    
    **Range**: N/A
  healthmonitor.timeout
    integer    **Definition**: Specifies the maximum time required for waiting for a response from the health check, in seconds.
    
    **Range**: N/A
  healthmonitor.type
    string    **Definition**: Specifies the health check protocol.
    
    **Range**: The value can be **TCP**, **UDP_CONNECT**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **TLS**. **UDP_CONNECT** indicates the UDP protocol.
  healthmonitor.url_path
    string    **Definition**: Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**. 
    
    **Range**: The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.
  healthmonitor.created_at
    string    **Definition**: Specifies the creation time. 
    
    **Range**: The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  healthmonitor.updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "healthmonitor": {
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
    "name": "elbv3_l2_2024_08_08_16_55_06",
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
  "request_id": "0e837340-f1bd-4037-8f61-9923d0f0b19e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
