# ShowGaussMySqlProxyList

This API is used to query the database proxy information.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **10**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowGaussMySqlProxyList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowGaussMySqlProxyList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowGaussMySqlProxyList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  proxy_list.[N].proxy.pool_id
    string    Proxy instance ID.
  proxy_list.[N].proxy.status
    string    Status of the proxy instance.
    
    Value:
    - **ACTIVE**: The proxy instance is normal.
    - **FAILED**: The proxy instance failed to be created.
    - **DELETED**: The proxy instance has been deleted.
    - **ABNORMAL**: The proxy instance is abnormal.
    - **ENABLING PROXY**: The database proxy is being enabled.
    - **DISABLING PROXY**: The database proxy is being disabled.
    - **ADDING PROXY NODE**: Nodes are being added to the proxy instance.
    - **DELETING READ REPLICAS FROM PROXY**: Read replicas are being removed from the proxy instance.
    - **ADDING READ REPLICAS TO PROXY**: Read replicas are being added to the proxy instance.
    - **CHANGING WEIGHTS**: The weights of read replicas for the proxy instance are being changed.
  proxy_list.[N].proxy.address
    string    Proxy read/write splitting address.
  proxy_list.[N].proxy.port
    integer    Proxy port.
  proxy_list.[N].proxy.pool_status
    string    Proxy instance status.
    
    Value:
    - **ACTIVE**: The proxy instance is normal.
    - **ABNORMAL**: The proxy instance is abnormal.
    - **FAILED**: The proxy instance failed to be created.
    - **DELETED**: The proxy instance has been deleted.
  proxy_list.[N].proxy.delay_threshold_in_seconds
    integer    Delay threshold in seconds.
  proxy_list.[N].proxy.elb_vip
    string    Virtual IP address in ELB mode.
  proxy_list.[N].proxy.eip
    string    EIP information.
  proxy_list.[N].proxy.vcpus
    string    Number of vCPUs of a proxy instance.
  proxy_list.[N].proxy.ram
    string    Memory size of the proxy instance.
  proxy_list.[N].proxy.node_num
    integer    Number of proxy nodes.
  proxy_list.[N].proxy.type
    string    **Definition**
    
    Read/Write mode of a proxy instance.
    
    **Range**
    
    - **readwrite**: readable and writable
    - **readonly**: read-only
  proxy_list.[N].proxy.created_at
    string    Time when a proxy instance was created.
  proxy_list.[N].proxy.updated_at
    string    Time when a proxy instance was updated.
  proxy_list.[N].proxy.support_ap_node
    boolean    Whether HTAP nodes are supported.
  proxy_list.[N].proxy.mode
    string    Proxy instance mode. The value is **Cluster**.
  proxy_list.[N].proxy.nodes.[N].id
    string    Proxy node ID.
  proxy_list.[N].proxy.nodes.[N].status
    string    Proxy node status.
    
    Value:
    - **ACTIVE**: The node is normal.
    - **ABNORMAL**: The node is abnormal.
    - **FAILED**: The node fails.
    - **DELETED**: The node has been deleted.
  proxy_list.[N].proxy.nodes.[N].name
    string    Proxy node name.
  proxy_list.[N].proxy.nodes.[N].role
    string    Role of the proxy node. It can be **master** or **slave**.
  proxy_list.[N].proxy.nodes.[N].az_code
    string    AZ.
  proxy_list.[N].proxy.nodes.[N].frozen_flag
    integer    Whether the proxy node is frozen.
    
    Value:
    - **0**: unfrozen
    - **1**: frozen
    - **2**: deleted after being frozen
  proxy_list.[N].proxy.flavor_ref
    string    Proxy specifications.
  proxy_list.[N].proxy.name
    string    Proxy instance name.
  proxy_list.[N].proxy.transaction_split
    string    Whether transaction splitting is enabled for the proxy instance. Value: **ON** or **OFF**.
  proxy_list.[N].proxy.connection_pool_type
    string    Connection pool type.
    
    Value:
    - **CLOSED**: The connection pool is not used.
    - **SESSION**: The session-level connection pool is used.
  proxy_list.[N].proxy.switch_connection_pool_type_enabled
    boolean    Whether the database proxy version supports session-level connection pool.
    
    Value:
    - **true**: supported
    - **false**: not supported
  proxy_list.[N].proxy.route_mode
    integer    Routing policy of the proxy instance.
    
    Value:
    - **0** (default value): weighted
    - **1**: load balancing (The primary node does not process read requests.)
    - **2**: load balancing (The primary node processes read requests.)
  proxy_list.[N].proxy.balance_route_mode_enabled
    boolean    Whether the database proxy version supports load balancing.
    
    Value:
    - **true**: supported
    - **false**: not supported
  proxy_list.[N].proxy.consistence_mode
    string    Consistency level. The parameter is left blank by default. Its value depends on the **session_consistence** parameter.
    - **session**: session consistency
    - **global**: global consistency
    - **eventual**: eventual consistency
  proxy_list.[N].proxy.subnet_id
    string    ID of the subnet that a proxy instance belongs to.
  proxy_list.[N].proxy.ssl_option
    string    Whether to enable SSL.
    
    **Range**
    - **true**: SSL is enabled.
    - **false**: SSL is disabled.
  proxy_list.[N].proxy.new_node_auto_add_status
    string    Whether new nodes are automatically associated with proxy instances.
    
    **Range**
    - **ON**: New nodes are automatically associated with proxy instances.
    - **OFF**: New nodes are not automatically associated with proxy instances.
  proxy_list.[N].proxy.new_node_weight
    integer    Read weight of a new node.
  proxy_list.[N].master_node.id
    string    Node ID.
  proxy_list.[N].master_node.instance_id
    string    Instance ID.
  proxy_list.[N].master_node.status
    string    Node status.
  proxy_list.[N].master_node.name
    string    Node name.
  proxy_list.[N].master_node.weight
    integer    Read weight of a node.
  proxy_list.[N].master_node.availability_zone.[N].code
    string    AZ code.
  proxy_list.[N].master_node.availability_zone.[N].description
    string    AZ description
  proxy_list.[N].readonly_nodes.[N].id
    string    Node ID.
  proxy_list.[N].readonly_nodes.[N].instance_id
    string    Instance ID.
  proxy_list.[N].readonly_nodes.[N].status
    string    Node status.
  proxy_list.[N].readonly_nodes.[N].name
    string    Node name.
  proxy_list.[N].readonly_nodes.[N].weight
    integer    Read weight of a node.
  proxy_list.[N].readonly_nodes.[N].availability_zone.[N].code
    string    AZ code.
  proxy_list.[N].readonly_nodes.[N].availability_zone.[N].description
    string    AZ description
  proxy_list.[N].htap_nodes.[N].id
    string    Node ID.
  proxy_list.[N].htap_nodes.[N].instance_id
    string    Instance ID.
  proxy_list.[N].htap_nodes.[N].status
    string    Node status.
  proxy_list.[N].htap_nodes.[N].name
    string    Node name.
  proxy_list.[N].htap_nodes.[N].weight
    integer    Read weight of a node.
  proxy_list.[N].htap_nodes.[N].availability_zone.[N].code
    string    AZ code.
  proxy_list.[N].htap_nodes.[N].availability_zone.[N].description
    string    AZ description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "proxy_list": [
    {
      "htap_nodes": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "AZ 1"
          }
        ],
        "id": "d23535333138462880bfa1838fdfced2no17",
        "instance_id": "517ea793ab91438cbfcd9c4b1c958b1ein17",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node03",
        "status": "ACTIVE",
        "weight": 100
      },
      "master_node": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "AZ 1"
          }
        ],
        "id": "c01a5645eb2c4fb6a9373542f5366e50no07",
        "instance_id": "7a871d6d494e4327ad2e326afb591108in07",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node01",
        "status": "ACTIVE",
        "weight": 0
      },
      "proxy": {
        "address": "192.168.125.69",
        "balance_route_mode_enabled": true,
        "connection_pool_type": "SESSION",
        "consistence_mode": "session",
        "created": "2022-07-14T16:26:58+0800",
        "delay_threshold_in_seconds": 30,
        "eip": "192.168.125.50",
        "elb_vip": "192.168.125.60",
        "mode": "Cluster",
        "name": "proxy-name",
        "new_node_auto_add_status": "ON",
        "new_node_weight": 100,
        "node_num": 2,
        "nodes": [
          {
            "az_code": "az1xahz",
            "frozen_flag": 0,
            "id": "db53a238a02240c49365e72e284a4890pn01",
            "name": "PROXY-2e7cf21d14794bafab623a334efd9ad8po01_0",
            "role": "master",
            "status": "ACTIVE"
          }
        ],
        "pool_id": "2e7cf21d14794bafab623a334efd9ad8po01",
        "pool_status": "ACTIVE",
        "port": 3306,
        "ram": 8,
        "route_mode": 1,
        "status": "ACTIVE",
        "subnet_id": "6991d82d-9166-4aff-a1fa-d2a8748b7084",
        "support_ap_node": "false;",
        "switch_connection_pool_type_enabled": true,
        "transaction_split": false,
        "type": "readwrite",
        "updated": "2022-07-18T09:24:18+0800",
        "vcpus": 4
      },
      "readonly_nodes": {
        "availability_zone": [
          {
            "code": "az1",
            "description": "AZ 1"
          }
        ],
        "id": "d23535333138462880bfa1838fdfced2no07",
        "instance_id": "7a871d6d494e4327ad2e326afb591108in07",
        "name": "taurus_mysql80_x86-ondemand-2-1U4G_1_202103070251274842281_node02",
        "status": "ACTIVE",
        "weight": 100
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
