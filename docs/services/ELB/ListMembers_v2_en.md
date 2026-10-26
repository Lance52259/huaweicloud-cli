# ListMembers

This API is used to query backend servers in a specific backend server group.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/pools/{{pool_id}}/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the ID of the backend server group.
  --address
    optional    string    query    Specifies the private IP address bound to the backend server..
  --admin_state_up
    optional    boolean    query    Specifies the administrative status of the backend server. The value can be **true** or **false**.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID.
    + If this parameter is not passed, resources in the default enterprise project are queried, and authentication is performed based on the default enterprise project.
    + If this parameter is passed, its value can be the ID of an existing enterprise project (resources in the specific enterprise project are required) or all_granted_eps (resources in all enterprise projects are queried).
  --id
    optional    string    query    Specifies the backend server ID.
  --limit
    optional    integer    query    Specifies the number of backend servers on each page.
  --marker
    optional    string    query    Specifies the ID of the backend server from which pagination query starts, that is, the ID of the last backend server on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --name
    optional    string    query    Specifies the backend server name.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --protocol_port
    optional    integer    query    Specifies the port used by the backend server.
  --subnet_id
    optional    string    query    Specifies the ID of the subnet where the backend server works.
  --weight
    optional    integer    query    Specifies the backend server weight.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListMembers/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListMembers/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "pool_id": "value",
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "admin_state_up": true,
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "protocol_port": 1,
    "subnet_id": "value",
    "weight": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListMembers/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  members.[N].id
    string    Specifies the backend server ID.
  members.[N].project_id
    string    Specifies the ID of the project where the backend server is used.
  members.[N].tenant_id
    string    Specifies the ID of the project where the backend server is used.
  members.[N].name
    string    Specifies the backend server name.
  members.[N].admin_state_up
    boolean    Specifies the administrative status of the backend server. This parameter can be used when adding or updating a backend server, but its actual value depends on whether the backend server exists. If backend servers exist, the value is **true**. Otherwise, the value is **false**.
  members.[N].protocol_port
    integer    Specifies the port and protocol used by the backend server.
  members.[N].subnet_id
    string    Specifies the ID of the subnet where the backend server works. This subnet must be in the same VPC as the subnet of the load balancer associated with the backend server. Only IPv4 subnets are supported.
  members.[N].address
    string    Specifies the IP address of the backend server. This IP address must be in the subnet specified by **subnet_id**, for example, **192.168.3.11**. The IP address can only be the IP address of the primary network interface.
  members.[N].weight
    integer    Specifies the weight of the backend server. Requests are routed to backend servers in the backend server group based on their weights. If the weight is set to **0**, the backend server will not accept new requests. This parameter is invalid when **lb_algorithm** of the backend server group to which the backend server belongs is set to **SOURCE_IP**.
  members.[N].operating_status
    string    Specifies the health of the backend server. The value can be one of the following:
    
    + **ONLINE**: The health check is successfully conducted and the backend server is running properly.
    + **OFFLINE**: The health check is abnormal and the backend server is running improperly. The load balancer stops distributing traffic to this server until it recovers.
    + **NO_MONITOR**: No health checks are configured, or the value of **admin_state_up** is **false**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "address": "10.0.0.8",
      "admin_state_up": true,
      "id": "9a7aff27-fd41-4ec1-ba4c-3eb92c629313",
      "name": "member-name",
      "operating_status": "ONLINE",
      "project_id": "1a3e005cf9ce40308c900bcb08e5320c",
      "protocol_port": 80,
      "subnet_id": "013d3059-87a4-45a5-91e9-d721068ae0b2",
      "tenant_id": "1a3e005cf9ce40308c900bcb08e5320c",
      "weight": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
