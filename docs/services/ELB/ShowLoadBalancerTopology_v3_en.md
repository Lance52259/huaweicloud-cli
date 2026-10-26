# ShowLoadBalancerTopology

This API is used to query the topology of a load balancer. The topology includes the load balancer and its listeners and backend server groups.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/topology`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener_id
    optional    string    query    **Definition**: Specifies the listener ID.
    Multiple values can be used for query in the format of *listener_id=xxx&listener_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener_name
    optional    string    query    **Definition**: Specifies the listener name.
    Multiple values can be used for query in the format of *listener_name=xxx&listener_name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener_protocol
    optional    string    query    **Definition**: Specifies the listener protocol.
    Multiple values can be used for query in the format of *listener_protocol=xxx&listener_protocol=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener_protocol_port
    optional    integer    query    **Definition**: Specifies the listener port.
    Multiple values can be used for query in the format of *listener_protocol_port=xxx&listener_protocol_port=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool_id
    optional    string    query    **Definition**: Specifies the ID of the backend server group.
    Multiple values can be used for query in the format of *pool_id=xxx&pool_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool_name
    optional    string    query    **Definition**: Specifies the name of the backend server group.
    Multiple values can be used for query in the format of *pool_name=xxx&pool_name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ShowLoadBalancerTopology/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ShowLoadBalancerTopology/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  },
  "query": {
    "listener_id": "value",
    "listener_name": "value",
    "listener_protocol": "value",
    "listener_protocol_port": 1,
    "pool_id": "value",
    "pool_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ShowLoadBalancerTopology/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  topology.nodes.loadbalancers.[N].id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  topology.nodes.loadbalancers.[N].name
    string    **Definition**: Specifies the load balancer name.
    
    **Range**: N/A
  topology.nodes.loadbalancers.[N].guaranteed
    boolean    **Definition**: Specifies whether the load balancer is a dedicated load balancer.
    
    **Range**:
    - **false**: The load balancer is a shared load balancer.
    - **true**: The load balancer is a dedicated load balancer.
  topology.nodes.loadbalancers.[N].l4_flavor_id
    string    **Definition**: Specifies the ID of a flavor at Layer 4.
    
    **Range**: N/A
  topology.nodes.loadbalancers.[N].l7_flavor_id
    string    **Definition**: Specifies the ID of a flavor at Layer 7.
    
    **Range**: N/A
  topology.nodes.loadbalancers.[N].vip_address
    string    **Definition**: Specifies the private IPv4 address.
    
    **Range**: N/A
  topology.nodes.loadbalancers.[N].ipv6_vip_address
    string    **Definition**: Specifies the private IPv6 address.
    
    **Range**: N/A
  topology.nodes.loadbalancers.[N].availability_zone_list.[N]
    array<string>    **Definition**: Specifies the list of AZs where the load balancers are created.
    
    **Range**: N/A
  topology.nodes.eips.[N].id
    string    **Definition**: Specifies the EIP ID.
    
    **Range**: N/A
  topology.nodes.eips.[N].ip_address
    string    **Definition**: Specifies the EIP.
    
    **Range**: N/A
  topology.nodes.eips.[N].ip_version
    integer    **Definition**: Specifies the EIP version.
    
    **Range**:
    - **4**: IPv4 EIP
    - **6**: IPv6 EIP
  topology.nodes.listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  topology.nodes.listeners.[N].name
    string    **Definition**: Specifies the listener name.
    
    **Range**: N/A
  topology.nodes.listeners.[N].protocol
    string    **Definition**: Specifies the listener protocol.
    
    **Range**: N/A
  topology.nodes.listeners.[N].protocol_port
    integer    **Definition**: Specifies the listening port.
    
    **Range**: N/A
  topology.nodes.listeners.[N].port_ranges.[N].start_port
    integer    **Definition**: Specifies the start port number.
    
    **Constraints**: N/A
    
    **Range**: 1-65535
    
    **Default value**: N/A
  topology.nodes.listeners.[N].port_ranges.[N].end_port
    integer    **Definition**: Specifies the end port number. 
    
    **Constraints**: The value must be greater than or equal to the start port number.
    
    **Range**: 1-65535
    
    **Default value**: N/A
  topology.nodes.pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  topology.nodes.pools.[N].name
    string    **Definition**: Specifies the backend server group name.
    
    **Range**: N/A
  topology.nodes.pools.[N].protocol
    string    **Definition**: Specifies the backend server group protocol.
    
    **Range**: N/A
  topology.nodes.pools.[N].type
    string    **Definition**: Specifies the backend server group type.
    
    **Range**: N/A
  topology.nodes.pools.[N].lb_algorithm
    string    **Definition**: Specifies the load balancing algorithm of the backend server group.
    
    **Range**: N/A
  topology.edges.[N].source
    string    **Definition**: Specifies the ID of the source resource.
    
    **Range**: N/A
  topology.edges.[N].target
    string    **Definition**: Specifies the ID of the target resource.
    **Range**: N/A
  topology.edges.[N].source_type
    string    **Definition**: Specifies the type of the source resource.
    
    **Range**: N/A
  topology.edges.[N].target_type
    string    **Definition**: Specifies the type of the target resource.
    
    **Range**: N/A
  topology.edges.[N].label
    string    **Definition**: Specifies the edge label information.
    
    **Range**: N/A
  topology.edges.[N].label_id
    string    **Definition**: Specifies the label ID.
    
    **Range**: N/A
  topology.labels.l7policies.[N].id
    string    **Definition**: Specifies the forwarding policy ID.
    
    **Range**: N/A
  topology.labels.l7policies.[N].name
    string    **Definition**: Specifies the forwarding policy name.
    
    **Range**: N/A
  topology.labels.l7policies.[N].priority
    string    **Definition**: Specifies the forwarding policy priority.
    
    **Range**: N/A
  topology.labels.l7policies.[N].action
    string    **Definition**: Specifies the forwarding policy action.
    
    **Range**: N/A
  topology.labels.l7policies.[N].admin_state_up
    boolean    **Definition**: Specifies whether to enable the forwarding policy.
    
    **Range**: N/A
  topology.labels.l7policies.[N].rules.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the forwarding rule.
    
    **Range**: The value can only be **true**.
    
    This parameter is unsupported. Please do not use it.
  topology.labels.l7policies.[N].rules.[N].compare_type
    string    **Definition**: Specifies how requests are matched with the forwarding rule.
    
    **Range**: If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  topology.labels.l7policies.[N].rules.[N].key
    string    **Definition**: Specifies the key of the match content.
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  topology.labels.l7policies.[N].rules.[N].project_id
    string    **Definition**: Specifies the ID of the project where the forwarding rule is used.
    
    **Range**: N/A
  topology.labels.l7policies.[N].rules.[N].type
    string    **Definition**: Specifies the forwarding rule type.
    
    **Range**:
    - **HOST_NAME**: A domain name will be used for matching.
    - **PATH**: A URL will be used for matching.
    - **METHOD**: A request method will be used for matching.
    - **HEADER**: A request header will be used for matching.
    - **QUERY_STRING**: A query string will be used for matching.
    - **SOURCE_IP**: A source IP address will be used for matching.
    - **COOKIE**: A cookie will be used for matching.
  topology.labels.l7policies.[N].rules.[N].value
    string    **Definition**: Specifies the value of the match item.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, the value can contain letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    
    - If **type** is set to **PATH** and **compare_type** to **STARTS_WITH** or **EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    
    - If **type** is set to **METHOD**, **SOURCE_IP**, **HEADER**, or **QUERY_STRING**, this parameter will not take effect, and **conditions** will be used to specify the key and value.
  topology.labels.l7policies.[N].rules.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the forwarding rule. This parameter is invalid. The default value is **ACTIVE**.
    
    **Range**:
    - **ACTIVE**: effective
    - **PENDING_CREATE**: creating
    - **ERROR**: incorrect configurations
  topology.labels.l7policies.[N].rules.[N].invert
    boolean    **Definition**: Specifies whether reverse matching is supported.
    
    **Range**: N/A
  topology.labels.l7policies.[N].rules.[N].id
    string    **Definition**: Specifies the forwarding rule ID.
    
    **Range**: N/A
  topology.labels.l7policies.[N].rules.[N].conditions.[N].key
    string    **Definition**: Specifies the key of match item.
    
    **Constraints**: All keys in the conditions list in the same rule must be the same.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **PATH**, **METHOD**, or **SOURCE_IP**, this parameter is an empty string.
    - If **type** is set to **HEADER**, **key** indicates the name of the request header, and **value** indicates the value of the request and response header. Each key can contain 1 to 40 characters, including letters, digits, hyphens (-), and underscores (_).
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The key is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed.
    
    **Default value**: N/A
  topology.labels.l7policies.[N].rules.[N].conditions.[N].value
    string    **Definition**: Specifies the value of the match item.
    
    **Constraints**: The value of each condition in a forwarding rule must be unique.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **key** is always an empty string and **value** indicates the domain name. Each value can contain 1 to 128 characters, including letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    - If **type** is set to **PATH**, **key** is always an empty string and **value** indicates the request path, which can contain 1 to 128 characters. If **compare_type** is set to **STARTS_WITH** or **EQUAL_TO** for a forwarding rule, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    - If **type** is set to **HEADER**, **key** indicates the name of the HTTP header parameter, and **value** indicates the value of the request header parameter. The value can contain 1 to 128 characters. Asterisks (*) and question marks (?) are allowed, but spaces and double quotation marks are not allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The value is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed. Asterisks (*) and question marks (?) are allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **METHOD**, **key** is always an empty string and **value** indicates the HTTP method. The value can be **GET**, **PUT**, **POST**, **DELETE**, **PATCH**, **HEAD**, or **OPTIONS**.
    
    - If **type** is set to **SOURCE_IP**, **key** is always an empty string and **value** indicates the source IP address of the request. The value is an IPv4 or IPv6 CIDR block, for example, 192.168.0.2/32 or 2049::49/64.
    
    **Default value**: N/A
  topology.labels.l7policies.[N].rules.[N].created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  topology.labels.l7policies.[N].rules.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "topology": {
    "edges": [
      {
        "label": null,
        "label_id": null,
        "source": "24000000-0000-0000-0000-100000000001",
        "source_type": "eips",
        "target": "10000000-0000-0000-0000-000000000001",
        "target_type": "loadbalancers"
      },
      {
        "label": null,
        "label_id": null,
        "source": "24000000-0000-0000-0000-100000000001",
        "source_type": "eips",
        "target": "10000000-0000-0000-0000-000000000001",
        "target_type": "loadbalancers"
      },
      {
        "label": null,
        "label_id": null,
        "source": "24000000-0000-0000-0000-100000000001",
        "source_type": "loadbalancers",
        "target": "20000000-0000-0000-0000-000000000001",
        "target_type": "listeners"
      },
      {
        "label": "default_pool",
        "label_id": null,
        "source": "20000000-0000-0000-0000-000000000001",
        "source_type": "listeners",
        "target": "40000000-0000-0000-0000-000000000001",
        "target_type": "pools"
      }
    ],
    "labels": {
      "l7policies": [
        {
          "action": "REDIRECT_TO_POOL",
          "admin_state_up": true,
          "id": "50000000-0000-0000-0000-000000000001",
          "name": "test-l7policy",
          "priority": 1,
          "rules": [
            {
              "compare_type": "EQUAL_TO",
              "conditions": [
                {
                  "key": null
                },
                {
                  "value": "www.test.com"
                }
              ],
              "id": "60000000-0000-0000-0000-000000000001",
              "type": "HOST_NAME",
              "value": "www.test.com"
            }
          ]
        }
      ]
    },
    "nodes": {
      "eips": [
        {
          "id": "24000000-0000-0000-0000-100000000001",
          "ip_address": "2420:2023:410:230:2188:8eb:f42b:d3b5",
          "ip_version": 6
        },
        {
          "id": "26000000-0000-0000-0000-000000000001",
          "ip_address": "10.185.106.199",
          "ip_version": 4
        }
      ],
      "listeners": [
        {
          "id": "20000000-0000-0000-0000-000000000001",
          "name": "test-listener",
          "port_ranges": null,
          "protocol": "TCP",
          "protocol_port": 8080
        }
      ],
      "loadbalancers": [
        {
          "availability_zone_list": [
            "AZ1",
            "AZ2"
          ],
          "guaranteed": true,
          "id": "10000000-0000-0000-0000-000000000001",
          "ipv6_vip_address": "2420:2023:410:230:2188:8eb:f42b:d3b5",
          "l4_flavor_id": "c5dc2b58-d5b7-40d3-8646-485aff8b70bd",
          "l7_flavor_id": "1b333094-bd31-4cb8-97e2-ea762fde3576",
          "name": "elb-topology",
          "vip_address": "172.16.8.148"
        }
      ],
      "pools": [
        {
          "id": "40000000-0000-0000-0000-000000000001",
          "lb_algorithm": "ROUND_ROBIN",
          "name": "test-pool",
          "protocol": "TCP",
          "type": "instance"
        }
      ]
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
