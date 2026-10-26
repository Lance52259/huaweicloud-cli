# ListPools

This API is used to query the backend server groups.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    Specifies supplementary information about the backend server group.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID. 
    + **all_granted_eps**: Resources in all enterprise projects are queried. 
    + **0**: resources in the default or specific enterprise project are queried.
  --healthmonitor_id
    optional    string    query    Specifies the ID of the health check configured for the backend server group.
  --id
    optional    string    query    Specifies the ID of the backend server group.
  --lb_algorithm
    optional    string    query    Specifies the load balancing algorithm used by the load balancer to route requests to the backend server group. The value options are as follows: **ROUND_ROBIN**: weighted round robin algorithm. **LEAST_CONNECTIONS**: weighted least connections algorithm **SOURCE_IP**: source IP hash algorithm When the value is **SOURCE_IP**, the weights of backend servers in the server group are invalid.
  --limit
    optional    integer    query    Specifies the number of backend server groups on each page.
  --loadbalancer_id
    optional    string    query    Specifies the ID of the load balancer associated with the backend server group.
  --marker
    optional    string    query    Specifies the ID of the backend server group from which pagination query starts, that is, the ID of the last backend server group on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --member_address
    optional    string    query    Specifies the IP address of backend servers in the backend server group.
  --member_device_id
    optional    string    query    Specifies the ID of the ECS corresponding to the backend server in the backend server group.
  --name
    optional    string    query    Specifies the backend server group name.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --protocol
    optional    string    query    Specifies the protocol that the backend server group uses to receive requests. TCP, UDP, and HTTP are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListPools/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListPools/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "enterprise_project_id": "value",
    "healthmonitor_id": "value",
    "id": "value",
    "lb_algorithm": "value",
    "limit": 1,
    "loadbalancer_id": "value",
    "marker": "value",
    "member_address": "value",
    "member_device_id": "value",
    "name": "value",
    "page_reverse": true,
    "protocol": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListPools/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  pools.[N].id
    string    Specifies the ID of the backend server group.
  pools.[N].project_id
    string    Specifies the ID of the project where the backend server group is used.
  pools.[N].tenant_id
    string    Specifies the ID of the project where the backend server group is used.
  pools.[N].name
    string    Specifies the name of the backend server group.
  pools.[N].description
    string    Specifies supplementary information about the backend server group.
  pools.[N].admin_state_up
    boolean    Specifies the administrative status of the backend server group. This parameter can only be set to **true**, and will not take effect.
  pools.[N].loadbalancers.[N].id
    string    Specifies the resource ID.
  pools.[N].listeners.[N].id
    string    Specifies the resource ID.
  pools.[N].members.[N].id
    string    Specifies the resource ID.
  pools.[N].healthmonitor_id
    string    Specifies the ID of the health check configured for the backend server group.
  pools.[N].session_persistence.type
    string    Specifies the sticky session type. The value can be one of the following: **SOURCE_IP**: Requests are distributed based on the client's IP address. Requests from the same IP address are sent to the same backend server. **HTTP_COOKIE**: When the client sends a request for the first time, the load balancer automatically generates a cookie and inserts the cookie into the response message. Subsequent requests will be sent to the backend server that processes the first request. **APP_COOKIE**: When the client sends a request for the first time, the backend server that receives the request generates a cookie and inserts the cookie into the response message. Subsequent requests will be sent to this backend server. When the protocol of the backend server is TCP, only **SOURCE_IP** takes effect. When the protocol of the backend server is HTTP, **HTTP_COOKIE** or **APP_COOKIE** takes effect.
  pools.[N].session_persistence.cookie_name
    string    Specifies the cookie name. This parameter can be specified only when the sticky session type is *APP_COOKIE**.
  pools.[N].session_persistence.persistence_timeout
    integer    Specifies the sticky session timeout duration in minutes. + If the protocol of the backend server is TCP or UDP, the value ranges from **1** to **60**. + If the protocol of the backend server is HTTP, the value ranges from **1** to **1440**. This parameter will not take effect when **type** is set to **APP_COOKIE**.
  pools.[N].protocol
    string    Specifies the protocol that the backend server group uses to receive requests.
  pools.[N].lb_algorithm
    string    Specifies the load balancing algorithm used by the load balancer to route requests to the backend server group. The value options are as follows: **ROUND_ROBIN**: weighted round robin algorithm; **LEAST_CONNECTIONS**: weighted least connections algorithm; *SOURCE_IP**: source IP hash algorithm. When the value is **SOURCE_IP**, the weights of backend servers in the server group are invalid.
  pools.[N].protection_status
    string    Specifies the protection status. The value can be one of the following:
    + **nonProtection** (default): The load balancer is not protected.
    + **consoleProtection**: **Modification Protection** is enabled on the console.
  pools.[N].protection_reason
    string    Specifies why the modification protection function is enabled.
    > This parameter is valid only when **protection_status** is set to **consoleProtection**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pools": [
    {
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
