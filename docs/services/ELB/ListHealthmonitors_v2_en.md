# ListHealthmonitors

This API is used to query the health checks.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/healthmonitors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    Specifies the administrative status of the health check. The value can be **true** (default) or **false**. **true**: the health check is enabled. **false**: the health check is disabled.
  --delay
    optional    integer    query    Specifies the interval between health checks in seconds. The value ranges from **1** to **50**.
  --domain_name
    optional    string    query    Specifies the domain name of HTTP requests during the health check. This parameter is valid only when **type** is set to **HTTP**. The value is left blank by default, indicating that the IP address specified in **vip_address** is used as the destination address of HTTP requests. The parameter value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter, for example, **www.huaweitest.com**.
  --expected_codes
    optional    string    query    Specifies the expected HTTP response status code. The default value is **200**.The value options are as follows: + A specific value, for example, 200+ A list of values that are separated with commas (,), for example, 200, 202+ A value range, for example, 200-204 This parameter is valid only when **type** is set to **HTTP**.This parameter is reserved.
  --http_method
    optional    string    query    Specifies the HTTP request method. The default value is **GET**. The value can be **GET**, **HEAD**, **POST**, **PUT**, **DELETE**, **TRACE**, **OPTIONS**, **CONNECT**, or **PATCH**. This parameter is valid only when **type** is set to **HTTP**.
  --id
    optional    string    query    Specifies the health check ID.
  --limit
    optional    integer    query    Specifies the number of health checks on each page.
  --marker
    optional    string    query    Specifies the ID of the health check from which pagination query starts, that is, the ID of the last health check on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --max_retries
    optional    integer    query    Specifies the maximum number of health check retries. The value ranges from **1** to **10**.
  --monitor_port
    optional    integer    query    Specifies the port used for the health check. The value is left blank by default, indicating that the port specified in **protocol_port** is used as the health check port.
  --name
    optional    string    query    Specifies the health check name.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --timeout
    optional    integer    query    Specifies the health check timeout duration in seconds. The value ranges from **1** to **50**.
    It is recommended that you set a value less than that of parameter **delay**.
  --type
    optional    string    query    Specifies the health check protocol. The value can be **TCP**, **UDP_CONNECT**, or **HTTP**.
  --url_path
    optional    string    query    Specifies the HTTP request path for the health check. The default value is **/**. The value must start with a slash (/). This parameter is valid only when the value of **type** is set to **HTTP**, for example, **/test**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListHealthmonitors/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListHealthmonitors/v2 --skeleton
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
    "delay": 1,
    "domain_name": "value",
    "expected_codes": "value",
    "http_method": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "max_retries": 1,
    "monitor_port": 1,
    "name": "value",
    "page_reverse": true,
    "timeout": 1,
    "type": "value",
    "url_path": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListHealthmonitors/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  healthmonitors.[N].id
    string    Specifies the health check ID.
  healthmonitors.[N].project_id
    string    Specifies the ID of the project where the health check is configured.
  healthmonitors.[N].tenant_id
    string    Specifies the ID of the project where the health check is configured.
  healthmonitors.[N].name
    string    Specifies the health check name.
  healthmonitors.[N].admin_state_up
    boolean    Specifies the administrative status of the health check. This parameter can be used when adding or updating a health check, but its actual value depends on whether the backend server exists. If backend servers exist, the value is **true**. Otherwise, the value is **false**.
  healthmonitors.[N].monitor_port
    integer    Specifies the port used for the health check. If this parameter is left blank, the port of the backend server group will be used by default.
  healthmonitors.[N].timeout
    integer    Specifies the timeout duration for the health check. It is recommended that you set a value less than that of parameter **delay**.
  healthmonitors.[N].type
    string    Specifies the health check protocol.
  healthmonitors.[N].expected_codes
    string    Specifies the expected HTTP response status code. 
    The value options are as follows: 
    
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204 
    
    This parameter is valid only when **type** is set to **HTTP**.
    This parameter is reserved.
  healthmonitors.[N].domain_name
    string    Specifies the domain name to which HTTP requests are sent during the health check. This parameter is valid only when **type** is set to **HTTP**. If this parameter is left blank, the virtual IP address of the load balancer is used as the destination address of HTTP requests by default. The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
  healthmonitors.[N].url_path
    string    Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**. The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.Note: This parameter is available only when **type** is set to **HTTP** or **HTTPS**.
  healthmonitors.[N].http_method
    string    Specifies the HTTP method. The value can be **GET**, **HEAD**, **POST**, **PUT**, **DELETE**, **TRACE**, **OPTIONS**, **CONNECT**, or **PATCH**. This parameter is valid only when **type** is set to **HTTP**. This parameter is reserved.
  healthmonitors.[N].delay
    integer    Specifies the interval between health checks, in seconds.
  healthmonitors.[N].max_retries
    integer    Specifies the maximum retries.
  healthmonitors.[N].pools.[N].id
    string    Specifies the resource ID.
  healthmonitors.[N].max_retries_down
    integer    Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. The value ranges from **1** to **10**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "healthmonitors": [
    {
      "admin_state_up": true,
      "delay": 5,
      "domain_name": null,
      "expected_codes": "200",
      "http_method": "GET",
      "id": "009a475e-c7d1-4b4f-aafa-47981fd13ebe",
      "max_retries": 3,
      "max_retries_down": 3,
      "monitor_port": null,
      "name": "",
      "pools": [
        {
          "id": "f8b2282b-1a40-425e-a667-603fd41c62a7"
        }
      ],
      "project_id": "060576798a80d5762fafc01a9b5eedc7",
      "tenant_id": "060576798a80d5762fafc01a9b5eedc7",
      "timeout": 3,
      "type": "HTTPS",
      "url_path": "/"
    },
    {
      "admin_state_up": true,
      "delay": 5,
      "domain_name": null,
      "expected_codes": "200",
      "http_method": "GET",
      "id": "00d3539a-6fe2-4351-bebd-9d1648706384",
      "max_retries": 3,
      "max_retries_down": 3,
      "monitor_port": null,
      "name": "",
      "pools": [
        {
          "id": "339126de-8c65-4269-89b6-de1ba2b64a14"
        }
      ],
      "project_id": "060576798a80d5762fafc01a9b5eedc7",
      "tenant_id": "060576798a80d5762fafc01a9b5eedc7",
      "timeout": 3,
      "type": "TCP",
      "url_path": "/"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
