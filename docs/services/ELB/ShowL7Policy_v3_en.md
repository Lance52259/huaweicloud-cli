# ShowL7Policy

This API is used to view the details of a forwarding policy.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/l7policies/{{l7policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    **Definition**: Specifies the forwarding policy ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ShowL7Policy/v3 --cli-profile=profileName --project_id=value --l7policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  l7policy.action
    string    **Definition**: Specifies the action of the forwarding policy.
    
    **Range**:
    + **REDIRECT_TO_POOL**: Requests are forwarded to another backend server group.
    + **REDIRECT_TO_LISTENER**: Requests are redirected to an HTTPS listener.
    + **REDIRECT_TO_URL**: Requests are redirected to another URL.
    + **FIXED_RESPONSE**: A fixed response body is returned.
    
    [**REDIRECT_TO_URL** and **FIXED_RESPONSE** are unsupported.](tag:hcso_dt)
  l7policy.admin_state_up
    boolean    **Definition**: Specifies the administrative status of the forwarding policy.
    
    **Range**: The value can only be **true**.
  l7policy.description
    string    **Definition**: Provides supplementary information about the forwarding policy.
    
    **Range**: N/A
  l7policy.id
    string    **Definition**: Specifies the forwarding policy ID.
    
    **Range**: N/A
  l7policy.listener_id
    string    **Definition**: Specifies the ID of the listener with which the forwarding policy is associated.
    
    **Range**: N/A
  l7policy.name
    string    **Definition**: Specifies the forwarding policy name.
    
    **Range**: N/A
  l7policy.position
    integer    **Definition**: Specifies the priority of the forwarding policy. The priority cannot be updated.
    
    This parameter is unsupported. Please do not use it.
  l7policy.priority
    integer    **Definition**: Specifies the priority of the forwarding policy. A smaller value indicates a higher priority.
    
    **Range**:
    - If **action** is set to **REDIRECT_TO_LISTENER**, the priority ranges from 0 to 10,000.
    - If **action** is set to other values, the priority ranges from 1 to 10,000.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  l7policy.project_id
    string    **Definition**: Specifies the ID of the project where the forwarding policy is used.
    
    **Range**: N/A
  l7policy.provisioning_status
    string    **Definition**: Specifies the provisioning status of the forwarding policy.
    
    **Range**:
    - **ACTIVE** (default): The forwarding policy is provisioned successfully.
    [- **ERROR**: The forwarding policy has the same rule as another forwarding policy added to the same listener.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
  l7policy.redirect_pool_id
    string    **Definition**: Specifies the ID of the backend server group to which requests will be forwarded.
    
    **Range**: N/A
  l7policy.redirect_listener_id
    string    **Definition**: Specifies the ID of the listener to which requests are redirected.
    
    **Range**: N/A
  l7policy.redirect_url
    string    **Definition**: Specifies the URL to which requests will be forwarded.
    
    **Range**: The value must be in the format of *protocol://host:port/path?query*.
    
    This parameter is unsupported. Please do not use it.
  l7policy.rules.[N].id
    string    **Definition**: Specifies the forwarding rule ID.
    
    **Range**: N/A
  l7policy.redirect_url_config.protocol
    string    **Definition**: Specifies the protocol for redirection.
    
    **Range**:
    - **HTTP**
    - **HTTPS**
    - **${protocol}**: indicates that the protocol in the request will be used.
  l7policy.redirect_url_config.host
    string    **Definition**: Specifies the name of the host that requests are redirected to.
    
    **Range**: The value can contain only letters, digits, hyphens (-), and periods (.) and must start with a letter or digit.
  l7policy.redirect_url_config.port
    string    **Definition**: Specifies the port that requests are redirected to.
    
    **Range**: N/A
  l7policy.redirect_url_config.path
    string    **Definition**: Specifies the path that requests are redirected to.
    
    **Range**: The value can contain only letters, digits, and special characters: _~';@^-%#&$.\*+?,=!:|\\/()\[\]{} and must start with a slash (/).
  l7policy.redirect_url_config.query
    string    **Definition**: Specifies the query string set in the URL for redirection. The following is an example:
    In the URL **https://www.example.com:8080/elb?type=loadbalancer**, if this parameter is set to **${query}&name=my_name**, the URL will be redirected to **https://www.example.com:8080/elb?type=loadbalancer&name=my_name**. In the example, **${query}** indicates **type=loadbalancer**. 
    
    **Range**: The value can contain only letters, digits, and the special characters: !$&'()\*+,-./:;=?@^_`. The letters are case-sensitive. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the requested URL.
  l7policy.redirect_url_config.status_code
    string    **Definition**: Specifies the status code returned after the requests are redirected.
    
    **Range**:
    - **301**
    - **302**
    - **303**
    - **307**
    - **308**
  l7policy.redirect_url_config.insert_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policy.redirect_url_config.insert_headers_config.configs.[N].value_type
    string    **Definition**: Specifies the request header type.
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
  l7policy.redirect_url_config.insert_headers_config.configs.[N].value
    string    **Definition**: Specifies the value of the request headers.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisks (*), and question marks (?) are also supported. The value cannot start or end with a space and cannot be any of the following: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id,
    x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip,
    x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out.
  l7policy.redirect_url_config.remove_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers you want to remove.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policy.redirect_pools_config.[N].pool_id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  l7policy.redirect_pools_config.[N].weight
    integer    **Definition**: Specifies the weight of the backend server group. Requests are routed to backend server groups based on their weights. The larger the weight is, the higher proportion of requests the backend server group receives. If the weight is set to 0, the backend server group will not accept new requests.
    
    **Range**: 0 to 100
  l7policy.redirect_pools_sticky_session_config.enable
    boolean    **Definition**: Specifies whether to enable sticky session for backend server groups configured in a forwarding policy.
    
    **Default value**: **false**, indicating that sticky session is disabled.
  l7policy.redirect_pools_sticky_session_config.enabled
    boolean    **Definition**: Specifies whether to enable sticky session for backend server groups configured in a forwarding policy.
    
    **Default value**: **false**, indicating that sticky session is disabled.
  l7policy.redirect_pools_sticky_session_config.timeout
    integer    **Definition**: Specifies the stickiness duration, in minutes.
    
    **Range**: 1 to 1440
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  l7policy.redirect_pools_extend_config.rewrite_url_enable
    boolean    **Definition**: Specifies whether to set **rewrite_url_enable** to **true**.
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  l7policy.redirect_pools_extend_config.rewrite_url_config.host
    string    **Definition**: Specifies the domain name of the host that requests are redirected to.
    
    **Range**: The value can contain letters, digits, hyphens (-), and periods (.), and must start with a letter or digit.
  l7policy.redirect_pools_extend_config.rewrite_url_config.path
    string    **Definition**: Specifies the path that requests are redirected to. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the request URL. If the number of regular expression match groups is less than the specified number, **${path}** is empty. If the dollar sign ($) is followed by a letter, the matching result is empty until the next special character appears, for example, **$abc#123**, and the matching result is **#123**. If the dollar sign ($) is followed by a special character, for example, **$#**, the matching result is **$#**.
    
    **Range**: The value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.+?,=!:|\/()
  l7policy.redirect_pools_extend_config.rewrite_url_config.query
    string    **Definition**: Specifies the query string set in the URL for redirection. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the request URL. If the number of regular expression match groups is less than the specified number, **${path}** is empty. If the dollar sign ($) is followed by a letter, the matching result is empty until the next special character appears, for example, **$abc#123**, and the matching result is **#123**. If the dollar sign ($) is followed by a special character, for example, **$#**, the matching result is **$#**.
    
    **Range**: The value can contain only letters, digits, and the special characters: !$&'()+,-./:;=?@^_`. The letters are case-sensitive.
  l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value_type
    string    **Definition**: Specifies the request header type.
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
  l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value
    string    **Definition**: Specifies the value of the request headers.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisks (*), and question marks (?) are also supported. The value cannot start or end with a space and cannot be any of the following: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id,
    x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip,
    x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out.
  l7policy.redirect_pools_extend_config.remove_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers you want to remove.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policy.redirect_pools_extend_config.traffic_limit_config.qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS).
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policy.redirect_pools_extend_config.traffic_limit_config.per_source_ip_qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS) from a source IP address (single client). 
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policy.redirect_pools_extend_config.traffic_limit_config.burst
    integer    **Definition**: Specifies the allowed burst queries if the number of queries exceeds the value specified for **qps**. If the number of burst queries exceeds the value specified for **burst**, 503 Service Unavailable will be returned to the client.
    
    **Range**: 0 to 100000. Unit: count/s.
  l7policy.redirect_pools_extend_config.cors_config.allow_origin.[N]
    array<string>    **Definition**: Specifies the origins that are allowed to access cross-origin resources through a browser.
    
    **Range** (value in a list):
    - Wildcards (*) indicate that all origins are allowed.
    - Each origin (excluding the wildcard) must start with **http://** or **https://** (in lowercase), followed by a valid domain name or level-1 wildcard domain name, for example, http://*.test.abc.example.com:80. It is optional to include a port number in a domain name.
  l7policy.redirect_pools_extend_config.cors_config.allow_methods.[N]
    array<string>    **Definition**: Specifies the HTTP methods that the specified URLs can use to access cross-origin resources.
    
    **Range**: N/A
  l7policy.redirect_pools_extend_config.cors_config.allow_headers.[N]
    array<string>    **Definition**: Specifies the request headers that can be carried in CORS requests.
    
    **Range**: N/A
  l7policy.redirect_pools_extend_config.cors_config.expose_headers.[N]
    array<string>    **Definition**: Specifies the headers that can be exposed.
    
    **Range**: N/A
  l7policy.redirect_pools_extend_config.cors_config.allow_credentials
    boolean    **Definition**: Specifies whether to allow credentials in CORS requests.
    
    **Range**:
    - **true**: Credentials are allowed.
    - **false**: Credentials are not allowed.
  l7policy.redirect_pools_extend_config.cors_config.max_age
    integer    **Definition**: Specifies the maximum duration a preflight request can be cached, in seconds.
    
    **Range**: -1 to 172800
  l7policy.redirect_pools_extend_config.traffic_mirror_config.target_ids.[N]
    array<string>    **Definition**: Specifies the IDs of the backend server groups that traffic is mirrored to.
    
    **Range**: N/A
  l7policy.redirect_pools_extend_config.traffic_mirror_config.mirror_request_body_enable
    boolean    Specifies whether to include the mirror request body. The default value is **true**.
    
    **Range**: N/A
  l7policy.fixed_response_config.status_code
    string    **Definition**: Specifies the HTTP status code. 
    
    **Range**: 200-299, 400-499, 500-599
  l7policy.fixed_response_config.content_type
    string    **Definition**: Specifies the format of the returned body.
    
    **Range**:
    - text/plain
    - text/css
    - text/html
    - application/javascript
    - application/json
  l7policy.fixed_response_config.message_body
    string    **Definition**: Specifies the content of the response message body.
    
    **Range**: N/A
  l7policy.fixed_response_config.insert_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policy.fixed_response_config.insert_headers_config.configs.[N].value_type
    string    **Definition**: Specifies the request header type.
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
  l7policy.fixed_response_config.insert_headers_config.configs.[N].value
    string    **Definition**: Specifies the value of the request headers.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisks (*), and question marks (?) are also supported. The value cannot start or end with a space and cannot be any of the following: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id,
    x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip,
    x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out.
  l7policy.fixed_response_config.remove_headers_config.configs.[N].key
    string    **Definition**: Specifies the key of the request headers you want to remove.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
  l7policy.fixed_response_config.traffic_limit_config.qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS).
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policy.fixed_response_config.traffic_limit_config.per_source_ip_qps
    integer    **Definition**: Specifies the maximum number of queries per second (QPS) from a source IP address (single client). 
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
  l7policy.fixed_response_config.traffic_limit_config.burst
    integer    **Definition**: Specifies the allowed burst queries if the number of queries exceeds the value specified for **qps**. If the number of burst queries exceeds the value specified for **burst**, 503 Service Unavailable will be returned to the client.
    
    **Range**: 0 to 100000. Unit: count/s.
  l7policy.created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policy.updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  l7policy.enterprise_project_id
    string    **Definition**: Specifies the enterprise project ID.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "l7policy": {
    "action": "REDIRECT_TO_POOL",
    "admin_state_up": true,
    "created_at": "2025-04-15T08:36:43Z",
    "description": "",
    "enterprise_project_id": "0",
    "fixed_response_config": null,
    "id": "10ebd807-54b1-4f73-a21e-4e7af939d13b",
    "listener_id": "8b9d7d2c-49dc-43ba-99f5-3bc476bdf10b",
    "name": "my policy",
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
  "request_id": "54961722be349499068aa73a5f91745a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
