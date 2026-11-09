# CreateL7Policy

This API is used to add a forwarding policy to a listener.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/l7policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy.action
    required    string    body    **Definition**: Specifies the action of the forwarding policy.
    
    **Constraints**:
    + **REDIRECT_TO_LISTENER** has the highest priority. If requests are to be redirected to an HTTPS listener, other forwarding policies of the listener will become invalid.
    + If **action** is set to **REDIRECT_TO_POOL**, the listener's protocol must be HTTP, HTTPS, or TERMINATED_HTTPS.
    + If **action** is set to **REDIRECT_TO_LISTENER**, the listener's protocol must be HTTP.
    [+ **REDIRECT_TO_URL** and **FIXED_RESPONSE** are unsupported.](tag:hcso_dt)
    **Range**:
    + **REDIRECT_TO_POOL**: Requests are forwarded to another backend server group.
    + **REDIRECT_TO_LISTENER**: Requests are redirected to an HTTPS listener.
    + **REDIRECT_TO_URL**: Requests are redirected to another URL.
    + **FIXED_RESPONSE**: A fixed response body is returned.
    
    **Default value**: N/A
  --l7policy.listener_id
    required    string    body    **Definition**: Specifies the ID of the listener with which the forwarding policy is associated.
    
    **Constraints**:
    + If **action** is set to **REDIRECT_TO_POOL**, the listener's protocol must be **HTTP** or **HTTPS**.
    + If **action** is set to **REDIRECT_TO_LISTENER**, the listener's protocol must be HTTP.
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the forwarding policy.
    
    **Constraints**: The value can only be **true**.
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.description
    optional    string    body    **Definition**: Provides supplementary information about the forwarding policy.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.fixed_response_config.content_type
    optional    string    body    **Definition**: Specifies the format of the returned body.
    
    **Constraints**: N/A
    
    **Range**:
    - text/plain
    - text/css
    - text/html
    - application/javascript
    - application/json
    
    **Default value**: N/A
  --l7policy.fixed_response_config.insert_headers_config.configs.[N].key
    optional    string    body    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: N/A
    
    [**Constraints**: 
    - The following cannot be used as a key of request headers:
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    - The following cannot be used as a key of response headers:
    connection, upgrade, content-length, or transfer-encoding](tag:test)
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
    
    **Default value**: N/A
  --l7policy.fixed_response_config.insert_headers_config.configs.[N].value
    optional    string    body    **Definition**: Specifies the value of the request headers.
    
    **Constraints**: If **value_type** is set to **SYSTEM_DEFINED**, the value can only be CLIENT-PORT, CLIENT-IP, ELB-PROTOCOL, ELB-ID, ELB-PORT, ELB-EIP, ELB-VIP, TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN, CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER, CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI, TLS-JA3, and TLS-JA4.
    
    TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN, CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER, CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI, TLS-JA3, and TLS-JA4 can only be specified for HTTPS and QUIC listeners.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisk (*), and question mark (?) are also supported. The value cannot start or end with a space. 
    [The following values are not allowed for request headers: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip, x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, and x-nuwa-trace-ne-out. 
    The following values are not allowed for response headers: connection, upgrade, content-length, or transfer-encoding.](tag:test)
    
    
    **Default value**: N/A
  --l7policy.fixed_response_config.insert_headers_config.configs.[N].value_type
    optional    string    body    **Definition**: Specifies the request header type.
    
    **Constraints**: N/A
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
    
    **Default value**: N/A
  --l7policy.fixed_response_config.message_body
    optional    string    body    **Definition**: Specifies the content of the response message body.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.fixed_response_config.remove_headers_config.configs.[N].key
    optional    string    body    **Definition**: Specifies the key of the header you want to remove from the request that matches the forwarding rule.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
    
    **Default value**: N/A
  --l7policy.fixed_response_config.status_code
    optional    string    body    **Definition**: Specifies the HTTP status code.
    
    **Constraints**: N/A
    
    **Range**: 200-299, 400-499, 500-599
    
    **Default value**: N/A
  --l7policy.fixed_response_config.traffic_limit_config.burst
    optional    integer    body    **Definition**: Specifies the allowed burst queries if the number of queries exceeds the value specified for **qps**. If the number of burst queries exceeds the value specified for **burst**, 503 Service Unavailable will be returned to the client.
    
    **Constraints**: N/A
    
    **Range**: 0 to 100000. Unit: count/s.
    
    **Default value**: N/A
  --l7policy.fixed_response_config.traffic_limit_config.per_source_ip_qps
    optional    integer    body    **Definition**: Specifies the maximum number of queries per second (QPS) from a source IP address (single client). 
    
    **Constraints**:
    - This parameter is not available for QUIC listeners. 
    - The value can be **0** or **null**. 
    - If **qps** is not set to **0**, **per_source_ip_qps** must be specified a smaller value than **qps**.
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
    
    **Default value**: N/A
  --l7policy.fixed_response_config.traffic_limit_config.qps
    optional    integer    body    **Definition**: Specifies the maximum number of queries per second (QPS).
    
    **Constraints**: N/A
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
    
    **Default value**: N/A
  --l7policy.name
    optional    string    body    **Definition**: Specifies the forwarding policy name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.position
    optional    integer    body    **Definition**: Specifies the priority of the forwarding policy.
    
    **Constraints**: The value cannot be updated.
    
    **Range**: N/A
    
    **Default value**: N/A
    This parameter is unsupported. Please do not use it.
  --l7policy.priority
    optional    integer    body    **Definition**: Specifies the priority of the forwarding policy. A smaller value indicates a higher priority.
    
    **Constraints**:
    - The priority must be unique for forwarding policies of the same listener[ (same direction)](tag:test). 
    - This parameter takes effect only when **enhance_l7policy_enable** is set to **true**. If this parameter is passed and **enhance_l7policy_enable** is set to **false**, an error will be returned.
    - If **enhance_l7policy_enable** is set to **false**, forwarding policies are automatically prioritized based on the original policy sorting logic. The priorities of domain names are independent from each other. For the same domain name, the priorities are sorted in the order of exact match (**EQUAL_TO**), prefix match (**STARTS_WITH**), and regular expression match (**REGEX**). If the matching types are the same, the longer the path is, the higher the priority is. If a forwarding policy contains only a domain name without a path specified, the path is **/**, and prefix match is used by default.
    
    [- This parameter is unsupported for shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **Range**:
    - If **action** is set to **REDIRECT_TO_LISTENER**, the priority ranges from 0 to 10,000.
    - If **action** is set to other values, the priority ranges from 1 to 10,000.
    
    **Default value**:
    - If this parameter is not passed and **enhance_l7policy_enable** is set to **false**, the priority of the new forwarding policy is 1.
    - If **action** is set to **REDIRECT_TO_LISTENER**, the priority of the new forwarding policy is **0**.
    - If **action** is set to other values, the priority of the new forwarding policy will be a sum of 1 and the highest priority of existing forwarding policy in the same listener by default.
        - If there is no forwarding policy, the priority of a new forwarding policy will be 1 by default.
        - If the priority of an existing forwarding policy is the maximum value (10,000), the forwarding policy will fail to be created because the maximum value will be exceeded. In this case, specify a value or adjust the priorities of existing forwarding policies.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --l7policy.project_id
    optional    string    body    **Definition**: Specifies the ID of the project where the forwarding policy is used.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_listener_id
    optional    string    body    **Definition**: Specifies the ID of the listener to which requests are redirected. This parameter is mandatory when **action** is set to **REDIRECT_TO_LISTENER**.
    
    **Constraints**:
    - The listener's protocol must be **HTTPS** or **TERMINATED_HTTPS**.
    - A listener added to another load balancer is not allowed.
    - This parameter cannot be passed in the API for adding or updating a forwarding policy if **action** is set to **REDIRECT_TO_POOL**.
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pool_id
    optional    string    body    **Definition**: Specifies the ID of the backend server group to which requests will be forwarded.
    
    **Constraints**:
    - This parameter takes effect only when **action** is set to **REDIRECT_TO_POOL**.
    - If this parameter is specified when **action** is set to **REDIRECT_TO_LISTENER**, an error will be reported.
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pools_config.[N].pool_id
    optional    string    body    **Definition**: Specifies the backend server group ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pools_config.[N].weight
    optional    string    body    **Definition**: Specifies the weight of the backend server group. Requests are routed to backend server groups based on their weights. The larger the weight is, the higher proportion of requests the backend server group receives. If the weight is set to 0, the backend server group will not accept new requests.
    
    **Constraints**: N/A
    
    **Range**: 0 to 100
    
    **Default value**: 1
  --l7policy.redirect_pools_extend_config.cors_config.allow_credentials
    optional    boolean    body    **Definition**: Specifies whether to allow credentials in CORS requests.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: Credentials are allowed.
    - **false**: Credentials are not allowed.
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.cors_config.allow_headers.[N]
    optional    array<string>    body    **Definition**: Specifies the request headers that can be carried in CORS requests.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.cors_config.allow_methods.[N]
    optional    array<string>    body    **Definition**: Specifies the HTTP methods that the specified URLs can use to access cross-origin resources.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.cors_config.allow_origin.[N]
    optional    array<string>    body    **Definition**: Specifies the origins that are allowed to access cross-origin resources through a browser.
    
    **Constraints**:
    - If the wildcard (*) is configured, no other values can be configured.
    - IP addresses are not supported.
    - Duplicate values are not allowed.
    
    **Range** (value in a list):
    - Wildcards (*) indicate that all origins are allowed.
    - Each origin (excluding the wildcard) must start with **http://** or **https://** (in lowercase), followed by a valid domain name or level-1 wildcard domain name, for example, http://*.test.abc.example.com:80. It is optional to include a port number in a domain name.
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.cors_config.expose_headers.[N]
    optional    array<string>    body    **Definition**: Specifies the headers that can be exposed.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.cors_config.max_age
    optional    integer    body    **Definition**: Specifies the maximum duration a preflight request can be cached, in seconds.
    
    **Constraints**: N/A
    
    **Range**: -1 to 172800
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].key
    optional    string    body    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: N/A
    
    [**Constraints**: 
    - The following cannot be used as a key of request headers:
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    - The following cannot be used as a key of response headers:
    connection, upgrade, content-length, or transfer-encoding](tag:test)
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value
    optional    string    body    **Definition**: Specifies the value of the request headers.
    
    **Constraints**: If **value_type** is set to **SYSTEM_DEFINED**, the value can only be CLIENT-PORT, CLIENT-IP, ELB-PROTOCOL, ELB-ID, ELB-PORT, ELB-EIP, ELB-VIP, TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN, CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER, CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI, TLS-JA3, and TLS-JA4.
    
    TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN, CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER, CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI, TLS-JA3, and TLS-JA4 can only be specified for HTTPS and QUIC listeners.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisk (*), and question mark (?) are also supported. The value cannot start or end with a space. 
    [The following values are not allowed for request headers: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip, x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, and x-nuwa-trace-ne-out. 
    The following values are not allowed for response headers: connection, upgrade, content-length, or transfer-encoding.](tag:test)
    
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.insert_headers_config.configs.[N].value_type
    optional    string    body    **Definition**: Specifies the request header type.
    
    **Constraints**: N/A
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.remove_headers_config.configs.[N].key
    optional    string    body    **Definition**: Specifies the key of the header you want to remove from the request that matches the forwarding rule.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.rewrite_url_config.host
    optional    string    body    **Definition**: Specifies the domain name of the host that requests are redirected to.
    
    **Constraints**: N/A
    
    **Range**: The value can contain letters, digits, hyphens (-), and periods (.), and must start with a letter or digit.
    
    **Default value**: **${host}**, indicating that the host in the request will be used.
  --l7policy.redirect_pools_extend_config.rewrite_url_config.path
    optional    string    body    **Definition**: Specifies the path that requests are redirected to. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the request URL. If the number of regular expression match groups is less than the specified number, **${path}** is empty. If the dollar sign ($) is followed by a letter, the matching result is empty until the next special character appears, for example, **$abc#123**, and the matching result is **#123**. If the dollar sign ($) is followed by a special character, for example, **$#**, the matching result is **$#**.
    
    **Constraints**: N/A
    
    **Range**: The value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.+?,=!:|\/()
    
    **Default value**: **${path}**, indicating that the path in the request will be used.
  --l7policy.redirect_pools_extend_config.rewrite_url_config.query
    optional    string    body    **Definition**: Specifies the query string set in the URL for redirection. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the request URL. If the number of regular expression match groups is less than the specified number, **${path}** is empty. If the dollar sign ($) is followed by a letter, the matching result is empty until the next special character appears, for example, **$abc#123**, and the matching result is **#123**. If the dollar sign ($) is followed by a special character, for example, **$#**, the matching result is **$#**.
    
    **Constraints**: N/A
    
    **Range**: The value can contain only letters, digits, and the special characters: !$&'()+,-./:;=?@^_`. The letters are case-sensitive.
    
    **Default value**: **${query}**, indicating that the query string in the request will be used.
  --l7policy.redirect_pools_extend_config.rewrite_url_enable
    optional    boolean    body    **Definition**: Specifies whether to set **rewrite_url_enable** to **true**.
  --l7policy.redirect_pools_extend_config.traffic_limit_config.burst
    optional    integer    body    **Definition**: Specifies the allowed burst queries if the number of queries exceeds the value specified for **qps**. If the number of burst queries exceeds the value specified for **burst**, 503 Service Unavailable will be returned to the client.
    
    **Constraints**: N/A
    
    **Range**: 0 to 100000. Unit: count/s.
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.traffic_limit_config.per_source_ip_qps
    optional    integer    body    **Definition**: Specifies the maximum number of queries per second (QPS) from a source IP address (single client). 
    
    **Constraints**:
    - This parameter is not available for QUIC listeners. 
    - The value can be **0** or **null**. 
    - If **qps** is not set to **0**, **per_source_ip_qps** must be specified a smaller value than **qps**.
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.traffic_limit_config.qps
    optional    integer    body    **Definition**: Specifies the maximum number of queries per second (QPS).
    
    **Constraints**: N/A
    
    **Range**: 0 to 100000. Unit: count/s. **0** indicates that QPS is not limited.
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.traffic_mirror_config.mirror_request_body_enable
    optional    boolean    body    Specifies whether to include the mirror request body. The default value is **true**.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pools_extend_config.traffic_mirror_config.target_ids.[N]
    optional    array<string>    body    **Definition**: Specifies the IDs of the backend server groups that traffic is mirrored to.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.redirect_pools_sticky_session_config.enable
    optional    boolean    body    **Definition**: Specifies whether to enable sticky session for backend server groups configured in a forwarding policy.
    
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: **false**, indicating that sticky session is disabled.
  --l7policy.redirect_pools_sticky_session_config.enabled
    optional    boolean    body    **Definition**: Specifies whether to enable sticky session for backend server groups configured in a forwarding policy.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: **false**, indicating that sticky session is disabled.
  --l7policy.redirect_pools_sticky_session_config.timeout
    optional    integer    body    **Definition**: Specifies the stickiness duration, in minutes.
    
    **Constraints**: N/A
    
    **Range**: 1 to 1440, in minutes
    
    **Default value**: 1440
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  --l7policy.redirect_url
    optional    string    body    **Definition**: Specifies the URL to which requests will be forwarded.
    
    **Constraints**: The value must be in the format of *protocol://host:port/path?query*. 
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  --l7policy.redirect_url_config.host
    optional    string    body    **Definition**: Specifies the name of the host that requests are redirected to.
    
    **Constraints**: N/A
    
    **Range**: The value can contain only letters, digits, hyphens (-), and periods (.) and must start with a letter or digit. 
    
    **Default value**: **${host}**, indicating that the host in the request will be used.
  --l7policy.redirect_url_config.insert_headers_config.configs.[N].key
    optional    string    body    **Definition**: Specifies the key of the request headers.
    
    **Constraints**: N/A
    
    [**Constraints**: 
    - The following cannot be used as a key of request headers:
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    - The following cannot be used as a key of response headers:
    connection, upgrade, content-length, or transfer-encoding](tag:test)
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
    
    **Default value**: N/A
  --l7policy.redirect_url_config.insert_headers_config.configs.[N].value
    optional    string    body    **Definition**: Specifies the value of the request headers.
    
    **Constraints**: If **value_type** is set to **SYSTEM_DEFINED**, the value can only be CLIENT-PORT, CLIENT-IP, ELB-PROTOCOL, ELB-ID, ELB-PORT, ELB-EIP, ELB-VIP, TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN, CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER, CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI, TLS-JA3, and TLS-JA4.
    
    TLS-PROTOCOL, TLS-CIPHER, CLIENTCERT-SUBJECTDN, CLIENTCERT-ISSUERDN, CLIENTCERT-FINGERPRINT, CLIENTCERT-CLIENTVERIFY, CLIENTCERT-SERIALNUMBER, CLIENTCERT, CLIENTCERT-CIPHERS, CLIENTCERT-END, TLS-ALPN-PROTOCOL, TLS-SNI, TLS-JA3, and TLS-JA4 can only be specified for HTTPS and QUIC listeners.
    
    **Range**: The value can contain 1 to 128 characters. ASCII codes 32 through 127 printable characters, asterisk (*), and question mark (?) are also supported. The value cannot start or end with a space. 
    [The following values are not allowed for request headers: connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, transparent, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-port, x-real-ip, x-forwarded-proto, x-forwarded-elb-ip, x-forwarded-elb-id, x-forwarded-elb-vip, x-nuwa-trace-ne-in, and x-nuwa-trace-ne-out. 
    The following values are not allowed for response headers: connection, upgrade, content-length, or transfer-encoding.](tag:test)
    
    
    **Default value**: N/A
  --l7policy.redirect_url_config.insert_headers_config.configs.[N].value_type
    optional    string    body    **Definition**: Specifies the request header type.
    
    **Constraints**: N/A
    
    **Range**:
    - **USER_DEFINED**: user-defined request headers.
    - **REFERENCE_HEADER**: references a field in the request header.
    - **SYSTEM_DEFINED**: The request header can only be set to a fixed value defined by the system. For details about the value list, see the value field description.
    
    **Default value**: N/A
  --l7policy.redirect_url_config.path
    optional    string    body    **Definition**: Specifies the path that requests are redirected to.
    
    **Constraints**: N/A
    
    **Range**: The value can contain only letters, digits, and special characters: _~';@^-%#&$.\*+?,=!:|\\/()\[\]{} and must start with a slash (/). $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the requested URL.
    
    **Default value**: **${path}**, indicating that the path in the request will be used.
  --l7policy.redirect_url_config.port
    optional    string    body    **Definition**: Specifies the port that requests are redirected to.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: **${port}**, indicating that the port in the request will be used.
  --l7policy.redirect_url_config.protocol
    optional    string    body    **Definition**: Specifies the protocol for redirection.
    
    **Constraints**: N/A
    
    **Range**:
    - **HTTP**
    - **HTTPS**
    - **${protocol}**: indicates that the protocol in the request will be used.
    
    **Default value**: **${protocol}**
  --l7policy.redirect_url_config.query
    optional    string    body    **Definition**: Specifies the query string set in the URL for redirection. The following is an example:
    
    In the URL **https://www.example.com:8080/elb?type=loadbalancer**, if this parameter is set to **${query}&name=my_name**, the URL will be redirected to **https://www.example.com:8080/elb?type=loadbalancer&name=my_name**. In the example, **${query}** indicates **type=loadbalancer**. 
    
    **Constraints**: N/A
    
    **Range**: The value can contain only letters, digits, and the special characters: !$&'()\*+,-./:;=?@^_`. The letters are case-sensitive. $1, $2, $3, and all the way to $9 match the wildcard asterisk (*) in the requested URL.
    
    **Default value**: **${query}**, indicating that the query string in the request will be used.
  --l7policy.redirect_url_config.remove_headers_config.configs.[N].key
    optional    string    body    **Definition**: Specifies the key of the header you want to remove from the request that matches the forwarding rule.
    
    **Constraints**: The following cannot be used as a key.
    connection, upgrade, content-length, transfer-encoding, keep-alive, te, host, cookie, remoteip, authority, x-forwarded-host, x-forwarded-for, x-forwarded-for-port, x-forwarded-tls-certificate-id, x-forwarded-tls-protocol, x-forwarded-tls-cipher, x-forwarded-elb-ip, x-forwarded-port, x-forwarded-elb-id, x-forwarded-elb-vip, x-real-ip, x-forwarded-proto, x-nuwa-trace-ne-in, or x-nuwa-trace-ne-out
    
    **Range**: The value can contain 1 to 40 characters, including letters (case-insensitive), digits, hyphens (-), and underscores (_).
    
    **Default value**: N/A
  --l7policy.redirect_url_config.status_code
    optional    string    body    **Definition**: Specifies the status code returned after the requests are redirected.
    
    **Constraints**: N/A
    
    **Range**:
    - **301**
    - **302**
    - **303**
    - **307**
    - **308**
  --l7policy.rules.[N].admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the forwarding rule.
    
    **Constraints**: The value can only be **true**.
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy.rules.[N].compare_type
    optional    string    body    **Definition**: Specifies how requests are matched with the forwarding rule.
    
    **Constraints**:
    - If **type** is set to **HOST_NAME**, the value can only be **EQUAL_TO**, and asterisks (*) can be used as wildcard characters.
    - If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
    - If **type** is set to **METHOD** or **SOURCE_IP**, the value can only be **EQUAL_TO**.
    - If **type** is set to **HEADER** or **QUERY_STRING**, the value can only be **EQUAL_TO**. Asterisks (*) and question marks (?) can be used as wildcard characters.
    
    **Range**:
    - **EQUAL_TO**: exact match
    - **REGEX**: regular expression match
    - **STARTS_WITH**: prefix match
    
    **Default value**: N/A
  --l7policy.rules.[N].conditions.[N].key
    optional    string    body    **Definition**: Specifies the key of match item.
    
    **Constraints**: All keys in the conditions list in the same rule must be the same.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **PATH**, **METHOD**, or **SOURCE_IP**, this parameter is an empty string.
    - If **type** is set to **HEADER**, **key** indicates the name of the request header, and **value** indicates the value of the request and response header. Each key can contain 1 to 40 characters, including letters, digits, hyphens (-), and underscores (_).
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The key is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed.
    
    **Default value**: N/A
  --l7policy.rules.[N].conditions.[N].value
    optional    string    body    **Definition**: Specifies the value of the match item.
    
    **Constraints**:
    - The key of each condition in a forwarding rule must be the same.
    - The value of each condition in a forwarding rule must be unique.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **key** is always an empty string and **value** indicates the domain name. Each value can contain 1 to 128 characters, including letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    - If **type** is set to **PATH**, **key** is always an empty string and **value** indicates the request path, which can contain 1 to 128 characters. If **compare_type** is set to **STARTS_WITH** or **EQUAL_TO** for a forwarding rule, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    - If **type** is set to **HEADER**, **key** indicates the name of the HTTP header parameter, and **value** indicates the value of the request header parameter. The value can contain 1 to 128 characters. Asterisks (*) and question marks (?) are allowed, but spaces and double quotation marks are not allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The value is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed. Asterisks (*) and question marks (?) are allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **METHOD**, **key** is always an empty string and **value** indicates the HTTP method. The value can be **GET**, **PUT**, **POST**, **DELETE**, **PATCH**, **HEAD**, or **OPTIONS**.
    - If **type** is set to **SOURCE_IP**, **key** is always an empty string and **value** indicates the source IP address of the request. The value is an IPv4 or IPv6 CIDR block, for example, 192.168.0.2/32 or 2049::49/64.
    **Default value**: N/A
  --l7policy.rules.[N].invert
    optional    boolean    body    **Definition**: Specifies whether reverse matching is supported.
    
    **Constraints**: N/A
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
    
    This parameter is unsupported. Please do not use it.
  --l7policy.rules.[N].key
    optional    string    body    **Definition**: Specifies the key of the match item. For example, if an HTTP header is used for matching, **key** is the name of the HTTP header parameter.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    This parameter is unsupported. Please do not use it.
  --l7policy.rules.[N].type
    optional    string    body    **Definition**: Specifies the forwarding rule type.
    
    **Constraints**:
    If **type** is set to **HOST_NAME**, **PATH**, **METHOD**, or **SOURCE_IP**, only one forwarding rule can be created for each type. If **type** is set to **HEADER** and **QUERY_STRING**, multiple forwarding rules can be created for each type.
    
    **Range**:
    - **HOST_NAME**: A domain name will be used for matching.
    - **PATH**: A URL will be used for matching.
    - **METHOD**: A request method will be used for matching.
    - **HEADER**: A request header will be used for matching.
    - **QUERY_STRING**: A query string will be used for matching.
    - **SOURCE_IP**: A source IP address will be used for matching.
    - **COOKIE**: A cookie will be used for matching.
    
    **Default value**: N/A
    
    [Only **HOST_NAME** and **PATH** are supported.](tag:hcso_dt)
  --l7policy.rules.[N].value
    optional    string    body    **Definition**: Specifies the value of the match item. For example, if a domain name is used for matching, **value** is the domain name.
    
    **Constraints**:
    - This parameter takes effect only when **conditions** is left blank.
    - If **type** is set to **HOST_NAME**, the value can contain letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    - If **type** is set to **PATH** and **compare_type** to **STARTS_WITH** or **EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    - If **type** is set to **METHOD**, **SOURCE_IP**, **HEADER**, or **QUERY_STRING**, this parameter will not take effect, and **conditions** will be used to specify the key and value.
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateL7Policy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateL7Policy/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "l7policy": {
      "action": "string",
      "admin_state_up": true,
      "description": "string",
      "fixed_response_config": {
        "content_type": "text/plain",
        "insert_headers_config": {
          "configs": [
            {
              "key": "string",
              "value": "string",
              "value_type": "string"
            }
          ]
        },
        "message_body": "string",
        "remove_headers_config": {
          "configs": [
            {
              "key": "string"
            }
          ]
        },
        "status_code": "string",
        "traffic_limit_config": {
          "burst": 0,
          "per_source_ip_qps": 0,
          "qps": 0
        }
      },
      "listener_id": "string",
      "name": "string",
      "position": 0,
      "priority": 0,
      "project_id": "string",
      "redirect_listener_id": "string",
      "redirect_pool_id": "string",
      "redirect_pools_config": [
        {
          "pool_id": "string",
          "weight": "string"
        }
      ],
      "redirect_pools_extend_config": {
        "cors_config": {
          "allow_credentials": true,
          "allow_headers": [
            {}
          ],
          "allow_methods": [
            {}
          ],
          "allow_origin": [
            {}
          ],
          "expose_headers": [
            {}
          ],
          "max_age": 0
        },
        "insert_headers_config": {
          "configs": [
            {
              "key": "string",
              "value": "string",
              "value_type": "string"
            }
          ]
        },
        "remove_headers_config": {
          "configs": [
            {
              "key": "string"
            }
          ]
        },
        "rewrite_url_config": {
          "host": "string",
          "path": "string",
          "query": "string"
        },
        "rewrite_url_enable": true,
        "traffic_limit_config": {
          "burst": 0,
          "per_source_ip_qps": 0,
          "qps": 0
        },
        "traffic_mirror_config": {
          "mirror_request_body_enable": true,
          "target_ids": [
            {}
          ]
        }
      },
      "redirect_pools_sticky_session_config": {
        "enable": true,
        "enabled": true,
        "timeout": 0
      },
      "redirect_url": "string",
      "redirect_url_config": {
        "host": "string",
        "insert_headers_config": {
          "configs": [
            {
              "key": "string",
              "value": "string",
              "value_type": "string"
            }
          ]
        },
        "path": "string",
        "port": "string",
        "protocol": "HTTP",
        "query": "author=xxx",
        "remove_headers_config": {
          "configs": [
            {
              "key": "string"
            }
          ]
        },
        "status_code": "301"
      },
      "rules": [
        {
          "admin_state_up": true,
          "compare_type": "string",
          "conditions": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "invert": true,
          "key": "string",
          "type": "string",
          "value": "string"
        }
      ]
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
hcloud ELB CreateL7Policy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Constraints**: N/A
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
    
    **Default value**: N/A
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

### Successful response example (HTTP 201)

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
