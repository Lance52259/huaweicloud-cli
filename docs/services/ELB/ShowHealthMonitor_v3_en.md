# ShowHealthMonitor

This API is used to view the details of a health check.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/healthmonitors/{{healthmonitor_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --healthmonitor_id
    required    string    path    **Definition**: Specifies the health check ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ShowHealthMonitor/v3 --cli-profile=profileName --project_id=value --healthmonitor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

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
    "name": "my-healthmonitor",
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
  "request_id": "08660101bcaff627f2f48730cf837e5f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
