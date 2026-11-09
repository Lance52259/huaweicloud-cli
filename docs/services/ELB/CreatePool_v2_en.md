# CreatePool

This API is used to add a backend server group. After multiple backend servers are added to a backend server group, requests are distributed among backend servers based on the load balancing algorithm configured for the backend server group and the weight set for each backend server.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool.lb_algorithm
    required    string    body    Specifies the load balancing algorithm used by the load balancer to route requests to the backend server group. The value options are as follows: **ROUND_ROBIN**: weighted round robin algorithm; **LEAST_CONNECTIONS**: weighted least connections algorithm; *SOURCE_IP**: source IP hash algorithm. When the value is **SOURCE_IP**, the weights of backend servers in the server group are invalid.
  --pool.protocol
    required    string    body    Specifies the protocol that the backend server group uses to receive requests. The value can be **TCP**, **UDP**, or **HTTP**. The relationships between the listener protocols and the backend server group protocols are as follows: + When the listener uses **TCP**, the backend server group must use **TCP**. + When the listener uses **UDP**, the backend server group must use *UDP**. + When the listener uses **HTTP** or **TERMINATED_HTTPS**, the backend server group must use **HTTP**.
  --pool.admin_state_up
    optional    boolean    body    Specifies the administrative status of the backend server group. This parameter can only be set to **true**, and will not take effect.
  --pool.description
    optional    string    body    Specifies supplementary information about the backend server group.
  --pool.listener_id
    optional    string    body    Specifies the ID of the listener associated with the backend server group. Specify either **listener_id** or **loadbalancer_id**, or both of them.
  --pool.loadbalancer_id
    optional    string    body    Specifies the ID of the load balancer associated with the backend server group. Specify either **listener_id** or **loadbalancer_id**, or both of them.
  --pool.name
    optional    string    body    Specifies the name of the backend server group.
  --pool.protection_reason
    optional    string    body    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
  --pool.protection_status
    optional    string    body    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  --pool.session_persistence.cookie_name
    optional    string    body    Specifies the cookie name. This parameter can be specified only when the sticky session type is *APP_COOKIE**.
  --pool.session_persistence.persistence_timeout
    optional    integer    body    Specifies the sticky session timeout duration in minutes. + If the protocol of the backend server is TCP or UDP, the value ranges from **1** to **60**. + If the protocol of the backend server is HTTP, the value ranges from **1** to **1440**. This parameter will not take effect when **type** is set to **APP_COOKIE**.
  --pool.session_persistence.type
    optional    string    body    Specifies the sticky session type. The value can be one of the following: **SOURCE_IP**: Requests are distributed based on the client's IP address. Requests from the same IP address are sent to the same backend server. **HTTP_COOKIE**: When the client sends a request for the first time, the load balancer automatically generates a cookie and inserts the cookie into the response message. Subsequent requests will be sent to the backend server that processes the first request. **APP_COOKIE**: When the client sends a request for the first time, the backend server that receives the request generates a cookie and inserts the cookie into the response message. Subsequent requests will be sent to this backend server. When the protocol of the backend server is TCP, only **SOURCE_IP** takes effect. When the protocol of the backend server is HTTP, **HTTP_COOKIE** or **APP_COOKIE** takes effect.
  --pool.tenant_id
    optional    string    body    Specifies the ID of the project where the backend server group is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreatePool/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreatePool/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "pool": {
      "admin_state_up": true,
      "description": "string",
      "lb_algorithm": "string",
      "listener_id": "string",
      "loadbalancer_id": "string",
      "name": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "protocol": "UDP",
      "session_persistence": {
        "cookie_name": "string",
        "persistence_timeout": 0,
        "type": "SOURCE_IP"
      },
      "tenant_id": "string"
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
hcloud ELB CreatePool/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  pool.id
    string    Specifies the ID of the backend server group.
  pool.project_id
    string    Specifies the ID of the project where the backend server group is used.
  pool.tenant_id
    string    Specifies the ID of the project where the backend server group is used.
  pool.name
    string    Specifies the name of the backend server group.
  pool.description
    string    Specifies supplementary information about the backend server group.
  pool.admin_state_up
    boolean    Specifies the administrative status of the backend server group. This parameter can only be set to **true**, and will not take effect.
  pool.loadbalancers.[N].id
    string    Specifies the resource ID.
  pool.listeners.[N].id
    string    Specifies the resource ID.
  pool.members.[N].id
    string    Specifies the resource ID.
  pool.healthmonitor_id
    string    Specifies the ID of the health check configured for the backend server group.
  pool.session_persistence.type
    string    Specifies the sticky session type. The value can be one of the following: **SOURCE_IP**: Requests are distributed based on the client's IP address. Requests from the same IP address are sent to the same backend server. **HTTP_COOKIE**: When the client sends a request for the first time, the load balancer automatically generates a cookie and inserts the cookie into the response message. Subsequent requests will be sent to the backend server that processes the first request. **APP_COOKIE**: When the client sends a request for the first time, the backend server that receives the request generates a cookie and inserts the cookie into the response message. Subsequent requests will be sent to this backend server. When the protocol of the backend server is TCP, only **SOURCE_IP** takes effect. When the protocol of the backend server is HTTP, **HTTP_COOKIE** or **APP_COOKIE** takes effect.
  pool.session_persistence.cookie_name
    string    Specifies the cookie name. This parameter can be specified only when the sticky session type is *APP_COOKIE**.
  pool.session_persistence.persistence_timeout
    integer    Specifies the sticky session timeout duration in minutes. + If the protocol of the backend server is TCP or UDP, the value ranges from **1** to **60**. + If the protocol of the backend server is HTTP, the value ranges from **1** to **1440**. This parameter will not take effect when **type** is set to **APP_COOKIE**.
  pool.protocol
    string    Specifies the protocol that the backend server group uses to receive requests.
  pool.lb_algorithm
    string    Specifies the load balancing algorithm used by the load balancer to route requests to the backend server group. The value options are as follows: **ROUND_ROBIN**: weighted round robin algorithm; **LEAST_CONNECTIONS**: weighted least connections algorithm; *SOURCE_IP**: source IP hash algorithm. When the value is **SOURCE_IP**, the weights of backend servers in the server group are invalid.
  pool.protection_status
    string    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  pool.protection_reason
    string    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "pool": {
    "admin_state_up": true,
    "description": "some description",
    "healthmonitor_id": "884dbec7-a8e3-4cb1-819c-2f53a1511a91",
    "id": "0551cd66-97bd-4f45-a2e7-9cbda1f126ef",
    "lb_algorithm": "ROUND_ROBIN",
    "listeners": [
      {
        "id": "56bb30ae-c067-42a9-bf02-dd1f26c01355"
      }
    ],
    "loadbalancers": [
      {
        "id": "10ecacba-c30b-4d5b-b228-7ba012dd1fcf"
      }
    ],
    "members": [
      {
        "id": "577f907d-3bde-496d-a6e2-7d618fe3ff18"
      }
    ],
    "name": "mypool",
    "project_id": "08e8157e9200d3ad2fdcc0076d50c484",
    "protection_reason": "",
    "protection_status": "nonProtection",
    "protocol": "TCP",
    "session_persistence": null,
    "tenant_id": "08e8157e9200d3ad2fdcc0076d50c484"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
