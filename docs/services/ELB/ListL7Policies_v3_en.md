# ListL7Policies

This API is used to query all forwarding policies.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/l7policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    optional    array<string>    query    **Definition**: Specifies the action of the forwarding policy.
    
    Multiple actions can be used for query in the format of *action=xxx&action=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    + **REDIRECT_TO_POOL**: Requests are forwarded to another backend server group.
    + **REDIRECT_TO_LISTENER**: Requests are redirected to an HTTPS listener.
    + **REDIRECT_TO_URL**: Requests are redirected to another URL.
    + **FIXED_RESPONSE**: A fixed response body is returned.
    
    **Default value**: N/A
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies the administrative status of the forwarding policy.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --description
    optional    array<string>    query    **Definition**: Provides supplementary information about the forwarding policy.
    
    Multiple descriptions can be used for query in the format of *description=xxx&description=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --display_all_rules
    optional    boolean    query    **Definition**: Specifies whether to display details about the forwarding rules in the forwarding policy.
    
    **Constraints**: N/A
    
    **Range**:
    + **true**: Details about the forwarding rules are displayed.
    + **false**: Only the rule IDs are displayed.
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of: *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:l7policies:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:l7policies:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **Definition**: Specifies the forwarding policy ID.
    
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --listener_id
    optional    array<string>    query    **Definition**: Specifies the ID of the listener with which the forwarding policy is associated.
    
    Multiple IDs can be used for query in the format of *listener_id=xxx&listener_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the forwarding policy name.
    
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
  --position
    optional    array<integer>    query    **Definition**: Specifies the priority of the forwarding policy.
    
    Multiple priorities can be used for query in the format of *position=xxx&position=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --priority
    optional    array<integer>    query    **Definition**: Specifies the priority of the forwarding policy. A smaller value indicates a higher priority.
    
    Multiple priorities can be used for query in the format of *priority=xxx&priority=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  --provisioning_status
    optional    array<string>    query    **Definition**: Specifies the provisioning status of the forwarding policy.
    
    Multiple provisioning statuses can be used for query in the format of *provisioning_status=xxx&provisioning_status=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    + **ACTIVE**: The forwarding policy is provisioned successfully.
    + **ERROR**: The forwarding policy has the same rule as another forwarding policy added to the same listener.
    
    **Default value**: N/A
  --redirect_listener_id
    optional    array<string>    query    **Definition**: Specifies the ID of the listener to which requests are redirected.
    
    Multiple IDs can be used for query in the format of *redirect_listener_id=xxx&redirect_listener_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --redirect_pool_id
    optional    array<string>    query    **Definition**: Specifies the ID of the backend server group to which requests will be forwarded.
    
    Multiple IDs can be used for query in the format of *redirect_pool_id=xxx&redirect_pool_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --redirect_url
    optional    array<string>    query    **Definition**: Specifies the URL to which requests will be forwarded.
    
    Multiple URLs can be used for query in the format of *redirect_url=xxx&redirect_url=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    This parameter is unsupported. Please do not use it.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListL7Policies/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListL7Policies/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": [
      "value1"
    ],
    "admin_state_up": true,
    "description": [
      "value1"
    ],
    "display_all_rules": true,
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "listener_id": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "position": [
      "value1"
    ],
    "priority": [
      "value1"
    ],
    "provisioning_status": [
      "value1"
    ],
    "redirect_listener_id": [
      "value1"
    ],
    "redirect_pool_id": [
      "value1"
    ],
    "redirect_url": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListL7Policies/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  l7policies.[N].action
    string    **Definition**: Specifies the action of the forwarding policy.
    
    **Range**:
    + **REDIRECT_TO_POOL**: Requests are forwarded to another backend server group.
    + **REDIRECT_TO_LISTENER**: Requests are redirected to an HTTPS listener.
    + **REDIRECT_TO_URL**: Requests are redirected to another URL.
    + **FIXED_RESPONSE**: A fixed response body is returned.
    
    [**REDIRECT_TO_URL** and **FIXED_RESPONSE** are unsupported.](tag:hcso_dt)
  l7policies.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the forwarding policy.
    
    **Range**: The value can only be **true**.
  l7policies.[N].description
    string    **Definition**: Provides supplementary information about the forwarding policy.
    
    **Range**: N/A
  l7policies.[N].id
    string    **Definition**: Specifies the forwarding policy ID.
    
    **Range**: N/A
  l7policies.[N].listener_id
    string    **Definition**: Specifies the ID of the listener with which the forwarding policy is associated.
    
    **Range**: N/A
  l7policies.[N].name
    string    **Definition**: Specifies the forwarding policy name.
    
    **Range**: N/A
  l7policies.[N].position
    integer    **Definition**: Specifies the priority of the forwarding policy. The priority cannot be updated.
    
    This parameter is unsupported. Please do not use it.
  l7policies.[N].priority
    integer    **Definition**: Specifies the priority of the forwarding policy. A smaller value indicates a higher priority.
    
    **Range**:
    - If **action** is set to **REDIRECT_TO_LISTENER**, the priority ranges from 0 to 10,000.
    - If **action** is set to other values, the priority ranges from 1 to 10,000.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  l7policies.[N].project_id
    string    **Definition**: Specifies the ID of the project where the forwarding policy is used.
    
    **Range**: N/A
  l7policies.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the forwarding policy.
    
    **Range**:
    - **ACTIVE** (default): The forwarding policy is provisioned successfully.
    [- **ERROR**: The forwarding policy has the same rule as another forwarding policy added to the same listener.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
  l7policies.[N].redirect_pool_id
    string    **Definition**: Specifies the ID of the backend server group to which requests will be forwarded.
    
    **Range**: N/A
  l7policies.[N].redirect_listener_id
    string    **Definition**: Specifies the ID of the listener to which requests are redirected.
    
    **Range**: N/A
  l7policies.[N].redirect_url
    string    **Definition**: Specifies the URL to which requests will be forwarded.
    
    **Range**: The value must be in the format of *protocol://host:port/path?query*.
    
    This parameter is unsupported. Please do not use it.
  l7policies.[N].rules.[N].id
    string    **Definition**: Specifies the forwarding rule ID.
    
    **Range**: N/A
  l7policies.[N].redirect_url_config.protocol
    string    **Definition**: Specifies the protocol for redirection.
    
    **Range**:
    - **HTTP**
    - **HTTPS**
    - **${protocol}**: indicates that the protocol in the request will be used.
  l7policies.[N].redirect_url_config.host
    string    **Definition**: Specifies the name of the host that requests are redirected to.
    
    **Range**: The value can contain only letters, digits, hyphens (-), and periods (.) and must start with a letter or digit.
  l7policies.[N].redirect_url_config.port
    string    **Definition**: Specifies the port that requests are redirected to.
    
    **Range**: N/A
  l7policies.[N].redirect_url_config.path
    string    **Definition**: Specifies the path that requests are redirected to.
    
    **Range**: The value can contain only letters, digits, and special characters: _~';@^-%#&$.\*+?,=!:|\\/()\[\]{} and must start with a slash (/).
  l7policies.[N].redirect_url_config.query
    string    **Definition**: Specifies the query string set in the URL for redirection. The following is an example:
    In the URL **https://www.example.com:8080/elb?type=loadbalancer**, if this parameter is set to **${query}&name=my_name**, the URL will be redirected to **https://www.example.com:8080/elb?type=loadbalancer&name=my_name**. In the example, **${query}** indicates **type=loadbalancer**. 
    
    **Range**: The value can contain only letters, digits, and the special characters: !$&'()\*+,-./:;=?@^_`. The letters are case-sensitive. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the requested URL.
  l7policies.[N].redirect_url_config.status_code
    string    **Definition**: Specifies the status code returned after the requests are redirected.
    
    **Range**:
    - **301**
    - **302**
    - **303**
    - **307**
    - **308**
  l7policies.[N].redirect_url_config.insert_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policies.[N].redirect_url_config.insert_headers_config.configs.[N].value_type
    string    **Definition**: Specifies the request header type.
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
  l7policies.[N].redirect_url_config.insert_headers_config.configs.[N].value
    string    **Definition**: Specifies the value of the request headers.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisks (*), and question marks (?) are also supported. The value cannot start or end with a space and cannot be any of the following: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id,
    x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip,
    x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out.
  l7policies.[N].redirect_url_config.remove_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers you want to remove.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policies.[N].redirect_pools_config.[N].pool_id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  l7policies.[N].redirect_pools_config.[N].weight
    integer    **Definition**: Specifies the weight of the backend server group. Requests are routed to backend server groups based on their weights. The larger the weight is, the higher proportion of requests the backend server group receives. If the weight is set to 0, the backend server group will not accept new requests.
    
    **Range**: 0 to 100
  l7policies.[N].redirect_pools_sticky_session_config.enable
    boolean    **Definition**: Specifies whether to enable sticky session for backend server groups configured in a forwarding policy.
    
    **Default value**: **false**, indicating that sticky session is disabled.
  l7policies.[N].redirect_pools_sticky_session_config.enabled
    boolean    **Definition**: Specifies whether to enable sticky session for backend server groups configured in a forwarding policy.
    
    **Default value**: **false**, indicating that sticky session is disabled.
  l7policies.[N].redirect_pools_sticky_session_config.timeout
    integer    **Definition**: Specifies the stickiness duration, in minutes.
    
    **Range**: 1 to 1440
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  l7policies.[N].redirect_pools_extend_config.rewrite_url_enable
    boolean    **Definition**: Specifies whether to set **rewrite_url_enable** to **true**.
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  l7policies.[N].redirect_pools_extend_config.rewrite_url_config.host
    string    **Definition**: Specifies the domain name of the host that requests are redirected to.
    
    **Range**: The value can contain letters, digits, hyphens (-), and periods (.), and must start with a letter or digit.
  l7policies.[N].redirect_pools_extend_config.rewrite_url_config.path
    string    **Definition**: Specifies the path that requests are redirected to. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the request URL. If the number of regular expression match groups is less than the specified number, **${path}** is empty. If the dollar sign ($) is followed by a letter, the matching result is empty until the next special character appears, for example, **$abc#123**, and the matching result is **#123**. If the dollar sign ($) is followed by a special character, for example, **$#**, the matching result is **$#**.
    
    **Range**: The value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.+?,=!:|\/()
  l7policies.[N].redirect_pools_extend_config.rewrite_url_config.query
    string    **Definition**: Specifies the query string set in the URL for redirection. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the request URL. If the number of regular expression match groups is less than the specified number, **${path}** is empty. If the dollar sign ($) is followed by a letter, the matching result is empty until the next special character appears, for example, **$abc#123**, and the matching result is **#123**. If the dollar sign ($) is followed by a special character, for example, **$#**, the matching result is **$#**.
    
    **Range**: The value can contain only letters, digits, and the special characters: !$&'()+,-./:;=?@^_`. The letters are case-sensitive.
  l7policies.[N].redirect_pools_extend_config.insert_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policies.[N].redirect_pools_extend_config.insert_headers_config.configs.[N].value_type
    string    **Definition**: Specifies the request header type.
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
  l7policies.[N].redirect_pools_extend_config.insert_headers_config.configs.[N].value
    string    **Definition**: Specifies the value of the request headers.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisks (*), and question marks (?) are also supported. The value cannot start or end with a space and cannot be any of the following: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id,
    x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip,
    x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out.
  l7policies.[N].redirect_pools_extend_config.remove_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers you want to remove.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policies.[N].redirect_pools_extend_config.traffic_limit_config.qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS).
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policies.[N].redirect_pools_extend_config.traffic_limit_config.per_source_ip_qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS) from a source IP address (single client). 
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policies.[N].redirect_pools_extend_config.traffic_limit_config.burst
    integer    **Definition**: Specifies the allowed burst queries if the number of queries exceeds the value specified for **qps**. If the number of burst queries exceeds the value specified for **burst**, 503 Service Unavailable will be returned to the client.
    
    **Range**: 0 to 100000. Unit: count/s.
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_origin.[N]
    array<string>    **Definition**: Specifies the origins that are allowed to access cross-origin resources through a browser.
    
    **Range** (value in a list):
    - Wildcards (*) indicate that all origins are allowed.
    - Each origin (excluding the wildcard) must start with **http://** or **https://** (in lowercase), followed by a valid domain name or level-1 wildcard domain name, for example, http://*.test.abc.example.com:80. It is optional to include a port number in a domain name.
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_methods.[N]
    array<string>    **Definition**: Specifies the HTTP methods that the specified URLs can use to access cross-origin resources.
    
    **Range**: N/A
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_headers.[N]
    array<string>    **Definition**: Specifies the request headers that can be carried in CORS requests.
    
    **Range**: N/A
  l7policies.[N].redirect_pools_extend_config.cors_config.expose_headers.[N]
    array<string>    **Definition**: Specifies the headers that can be exposed.
    
    **Range**: N/A
  l7policies.[N].redirect_pools_extend_config.cors_config.allow_credentials
    boolean    **Definition**: Specifies whether to allow credentials in CORS requests.
    
    **Range**:
    - **true**: Credentials are allowed.
    - **false**: Credentials are not allowed.
  l7policies.[N].redirect_pools_extend_config.cors_config.max_age
    integer    **Definition**: Specifies the maximum duration a preflight request can be cached, in seconds.
    
    **Range**: -1 to 172800
  l7policies.[N].redirect_pools_extend_config.traffic_mirror_config.target_ids.[N]
    array<string>    **Definition**: Specifies the IDs of the backend server groups that traffic is mirrored to.
    
    **Range**: N/A
  l7policies.[N].redirect_pools_extend_config.traffic_mirror_config.mirror_request_body_enable
    boolean    Specifies whether to include the mirror request body. The default value is **true**.
    
    **Range**: N/A
  l7policies.[N].fixed_response_config.status_code
    string    **Definition**: Specifies the HTTP status code. 
    
    **Range**: 200-299, 400-499, 500-599
  l7policies.[N].fixed_response_config.content_type
    string    **Definition**: Specifies the format of the returned body.
    
    **Range**:
    - text/plain
    - text/css
    - text/html
    - application/javascript
    - application/json
  l7policies.[N].fixed_response_config.message_body
    string    **Definition**: Specifies the content of the response message body.
    
    **Range**: N/A
  l7policies.[N].fixed_response_config.insert_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policies.[N].fixed_response_config.insert_headers_config.configs.[N].value_type
    string    **Definition**: Specifies the request header type.
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
  l7policies.[N].fixed_response_config.insert_headers_config.configs.[N].value
    string    **Definition**: Specifies the value of the request headers.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisks (*), and question marks (?) are also supported. The value cannot start or end with a space and cannot be any of the following: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id,
    x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip,
    x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out.
  l7policies.[N].fixed_response_config.remove_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers you want to remove.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policies.[N].fixed_response_config.traffic_limit_config.qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS).
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policies.[N].fixed_response_config.traffic_limit_config.per_source_ip_qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS) from a source IP address (single client). 
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policies.[N].fixed_response_config.traffic_limit_config.burst
    integer    **Definition**: Specifies the allowed burst queries if the number of queries exceeds the value specified for **qps**. If the number of burst queries exceeds the value specified for **burst**, 503 Service Unavailable will be returned to the client.
    
    **Range**: 0 to 100000. Unit: count/s.
  l7policies.[N].created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policies.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policies.[N].enterprise_project_id
    string    **Definition**: Specifies the enterprise project ID.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "l7policies": [
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "created_at": "2025-04-15T08:36:43Z",
      "description": "",
      "enterprise_project_id": "0",
      "fixed_response_config": null,
      "id": "10ebd807-54b1-4f73-a21e-4e7af939d13b",
      "listener_id": "8b9d7d2c-49dc-43ba-99f5-3bc476bdf10b",
      "name": "",
      "position": 100,
      "priority": 1,
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "provisioning_status": "ACTIVE",
      "redirect_listener_id": null,
      "redirect_pool_id": null,
      "redirect_pools_config": [
        {
          "pool_id": "599fdd99-d908-4dff-9db3-15eec274dfed",
          "weight": 100
        }
      ],
      "redirect_pools_extend_config": {
        "cors_config": null,
        "insert_headers_config": {
          "configs": [
            {
              "key": "test",
              "value": "xxx",
              "value_type": "USER_DEFINED"
            }
          ]
        },
        "remove_headers_config": {
          "configs": [
            {
              "key": "req-trace-id"
            }
          ]
        },
        "rewrite_url_config": null,
        "rewrite_url_enable": false,
        "traffic_limit_config": null,
        "traffic_mirror_config": null
      },
      "redirect_pools_sticky_session_config": {
        "enable": false,
        "timeout": 1000
      },
      "redirect_url": null,
      "redirect_url_config": null,
      "rules": [
        {
          "id": "a8310d08-6d4c-413a-aa45-7e43f8183193"
        }
      ],
      "updated_at": "2025-04-15T11:49:56Z"
    },
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "created_at": "2025-02-13T09:00:01Z",
      "description": "",
      "enterprise_project_id": "0",
      "fixed_response_config": null,
      "id": "1534dd84-44bf-4e0c-84b0-8842d5f828e2",
      "listener_id": "13b7b0e3-4cf6-428e-af88-051365930b71",
      "name": "l7policy-67",
      "position": 100,
      "priority": 5,
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "provisioning_status": "ACTIVE",
      "redirect_listener_id": null,
      "redirect_pool_id": "9aca3ee0-a19a-4a14-8712-4b3e0e3d890c",
      "redirect_pools_config": [],
      "redirect_pools_extend_config": null,
      "redirect_pools_sticky_session_config": {
        "enable": false,
        "timeout": 1440
      },
      "redirect_url": null,
      "redirect_url_config": null,
      "rules": [
        {
          "id": "03b0acc5-07e5-4c1d-a89e-d97ae9c94ab3"
        }
      ],
      "updated_at": "2025-02-13T09:00:01Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1534dd84-44bf-4e0c-84b0-8842d5f828e2",
    "previous_marker": "10ebd807-54b1-4f73-a21e-4e7af939d13b"
  },
  "request_id": "c50b2ac7bb869fd6c37c1a449632097d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
