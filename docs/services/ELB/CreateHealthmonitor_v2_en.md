# CreateHealthmonitor

This API is used to configure a health check for a backend server group.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/healthmonitors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --healthmonitor.delay
    required    integer    body    Specifies the interval between health checks.
  --healthmonitor.max_retries
    required    integer    body    Specifies the maximum retries.
  --healthmonitor.pool_id
    required    string    body    Specifies the ID of the backend server group associated with the health check.
  --healthmonitor.timeout
    required    integer    body    Specifies the timeout duration for the health check. It is recommended that you set a value less than that of parameter **delay**.
  --healthmonitor.type
    required    string    body    Health Check
  --healthmonitor.admin_state_up
    optional    boolean    body    Specifies the administrative status of the health check. This parameter can be used when adding or updating a health check, but its actual value depends on whether the backend server exists. If backend servers exist, the value is **true**. Otherwise, the value is **false**.
  --healthmonitor.domain_name
    optional    string    body    Specifies the domain name to which HTTP requests are sent during the health check. This parameter is valid only when **type** is set to **HTTP**. If this parameter is left blank, the virtual IP address of the load balancer is used as the destination address of HTTP requests by default. The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
  --healthmonitor.expected_codes
    optional    string    body    Specifies the expected HTTP response status code. 
    The value options are as follows: 
    
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204 
    
    This parameter is valid only when **type** is set to **HTTP**.
    This parameter is reserved.
  --healthmonitor.http_method
    optional    string    body    Specifies the HTTP method. The value can be **GET**, **HEAD**, **POST**, **PUT**, **DELETE**, **TRACE**, **OPTIONS**, **CONNECT**, or **PATCH**. This parameter is valid only when **type** is set to **HTTP**. This parameter is reserved.
  --healthmonitor.monitor_port
    optional    integer    body    Specifies the port used for the health check. If this parameter is left blank, the port of the backend server group will be used by default.
  --healthmonitor.name
    optional    string    body    Specifies the health check name.
  --healthmonitor.tenant_id
    optional    string    body    Specifies the ID of the project where the health check is configured.
  --healthmonitor.url_path
    optional    string    body    Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**. The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.Note: This parameter is available only when **type** is set to **HTTP** or **HTTPS**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateHealthmonitor/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateHealthmonitor/v2 --skeleton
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
      "monitor_port": 0,
      "name": "string",
      "pool_id": "string",
      "tenant_id": "string",
      "timeout": 0,
      "type": "TCP",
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
hcloud ELB CreateHealthmonitor/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  healthmonitor.id
    string    Specifies the health check ID.
  healthmonitor.project_id
    string    Specifies the ID of the project where the health check is configured.
  healthmonitor.tenant_id
    string    Specifies the ID of the project where the health check is configured.
  healthmonitor.name
    string    Specifies the health check name.
  healthmonitor.admin_state_up
    boolean    Specifies the administrative status of the health check. This parameter can be used when adding or updating a health check, but its actual value depends on whether the backend server exists. If backend servers exist, the value is **true**. Otherwise, the value is **false**.
  healthmonitor.monitor_port
    integer    Specifies the port used for the health check. If this parameter is left blank, the port of the backend server group will be used by default.
  healthmonitor.timeout
    integer    Specifies the timeout duration for the health check. It is recommended that you set a value less than that of parameter **delay**.
  healthmonitor.type
    string    Specifies the health check protocol.
  healthmonitor.expected_codes
    string    Specifies the expected HTTP response status code. 
    The value options are as follows: 
    
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204 
    
    This parameter is valid only when **type** is set to **HTTP**.
    This parameter is reserved.
  healthmonitor.domain_name
    string    Specifies the domain name to which HTTP requests are sent during the health check. This parameter is valid only when **type** is set to **HTTP**. If this parameter is left blank, the virtual IP address of the load balancer is used as the destination address of HTTP requests by default. The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
  healthmonitor.url_path
    string    Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**. The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.Note: This parameter is available only when **type** is set to **HTTP** or **HTTPS**.
  healthmonitor.http_method
    string    Specifies the HTTP method. The value can be **GET**, **HEAD**, **POST**, **PUT**, **DELETE**, **TRACE**, **OPTIONS**, **CONNECT**, or **PATCH**. This parameter is valid only when **type** is set to **HTTP**. This parameter is reserved.
  healthmonitor.delay
    integer    Specifies the interval between health checks, in seconds.
  healthmonitor.max_retries
    integer    Specifies the maximum retries.
  healthmonitor.pools.[N].id
    string    Specifies the resource ID.
  healthmonitor.max_retries_down
    integer    Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. The value ranges from **1** to **10**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "healthmonitor": {
    "admin_state_up": true,
    "delay": 10,
    "domain_name": "www.test.com",
    "expected_codes": "200",
    "http_method": "GET",
    "id": "2dca3867-98c5-4cde-8f2c-b89ae6bd7e36",
    "max_retries": 10,
    "max_retries_down": 3,
    "monitor_port": 112,
    "name": "",
    "pools": [
      {
        "id": "bb44bffb-05d9-412c-9d9c-b189d9e14193"
      }
    ],
    "project_id": "145483a5107745e9b3d80f956713e6a3",
    "tenant_id": "145483a5107745e9b3d80f956713e6a3",
    "timeout": 10,
    "type": "HTTP",
    "url_path": "/"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
