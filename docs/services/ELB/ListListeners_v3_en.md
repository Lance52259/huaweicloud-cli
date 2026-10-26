# ListListeners

This API is used to query listeners.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies the administrative status of the listener.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --client_ca_tls_container_ref
    optional    array<string>    query    **Definition**: Specifies the ID of the CA certificate used by the listener.
    
    Multiple IDs can be used for query in the format of *client_ca_tls_container_ref=xxx&client_ca_tls_container_ref=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --client_timeout
    optional    array<integer>    query    **Definition**: Specifies the timeout duration for waiting for a response from a client, in seconds. There are two situations:
    
    + If the client fails to send a request header to the load balancer within the timeout duration, the request will be interrupted.
    
    + If the interval between two consecutive request bodies reaching the load balancer is greater than the timeout duration, the connection will be disconnected.
    
    Multiple durations can be used for query in the format of *client_timeout=xxx&client_timeout=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --connection_limit
    optional    array<integer>    query    **Definition**: Specifies the maximum number of connections that the listener can establish with backend servers. 
    
    Multiple values can be used for query in the format of *connection_limit=xxx&connection_limit=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --default_pool_id
    optional    array<string>    query    **Definition**: Specifies the ID of the default backend server group. If there is no matched forwarding policy, requests will be routed to the default backend server group.
    
    Multiple IDs can be used for query in the format of *default_pool_id=xxx&default_pool_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --default_tls_container_ref
    optional    array<string>    query    **Definition**: Specifies the ID of the server certificate used by the listener.
    
    Multiple IDs can be used for query in the format of *default_tls_container_ref=xxx&default_tls_container_ref=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --description
    optional    array<string>    query    **Definition**: Provides supplementary information about the listener.
    
    Multiple descriptions can be used for query in the format of *description=xxx&description=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --enable_member_retry
    optional    boolean    query    **Definition**: Specifies whether to enable health check retries for backend servers. 
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable health check retries) or **false** (disable health check retries).
    
    **Default value**: N/A
  --enhance_l7policy_enable
    optional    boolean    query    **Definition**: Specifies whether to enable advanced forwarding. If you enable this function, you can configure more flexible forwarding policies and rules.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
    
    [This function is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of:
    *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:listeners:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:listeners:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --http2_enable
    optional    boolean    query    **Definition**: Specifies whether to use HTTP/2 if you want the clients to use HTTP/2 to communicate with the load balancer. Request forwarding using HTTP/2 improves the access performance between your application and the load balancer. However, the load balancer still uses HTTP/1.x to forward requests to the backend server.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --id
    optional    array<string>    query    **Definition**: Specifies the listener ID.
    
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --include_recycle_bin
    optional    boolean    query    **Definition**: Specifies whether to query the listeners associated with the load balancers in the recycle bin.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: Listeners associated with the load balancers in the recycle bin are returned.
    - **false**: Listeners associated with the load balancers in the recycle bin are not returned.
    
    **Default value**: N/A
  --keepalive_timeout
    optional    array<integer>    query    **Definition**: Specifies the idle timeout duration, in seconds. If the load balancer receives no requests within the idle timeout duration, it will disconnect the connection with the client and establish a new connection when there is a new request.
    
    Multiple durations can be used for query in the format of *keepalive_timeout=xxx&keepalive_timeout=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --loadbalancer_id
    optional    array<string>    query    **Definition**: Specifies the ID of the load balancer that the listener is added to.
    
    Multiple IDs can be used for query in the format of *loadbalancer_id=xxx&loadbalancer_id=xxx*.
    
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
  --member_address
    optional    array<string>    query    **Definition**: Specifies the IP address of the backend server. This is a query parameter and will not be included in the response.
    
    Multiple IP addresses can be used for query in the format of *member_address=xxx&member_address=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_device_id
    optional    array<string>    query    **Definition**: Specifies the ID of the ECS that is associated with the load balancer as a backend server. This is a query parameter and will not be included in the response.
    
    Multiple IDs can be used for query in the format of *member_device_id=xxx&member_device_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_instance_id
    optional    array<string>    query    **Definition**: Specifies the backend server ID. This is a query parameter and will not be included in the response.
    
    Multiple IDs can be used for query in the format of *member_instance_id=xxx&member_instance_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_timeout
    optional    array<integer>    query    **Definition**: Specifies the timeout duration for waiting for a response from a backend server, in seconds. If the backend server fails to respond after the timeout duration elapses, the load balancer will stop waiting and return HTTP 504 Gateway Timeout to the client.
    
    Multiple durations can be used for query in the format of *member_timeout=xxx&member_timeout=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the name of the listener added to the load balancer.
    
    Multiple names can be used for query in the format of *name=xxx&name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --nat64_enable
    optional    boolean    query    **Definition**: Specifies whether to set **nat64_enable** to **true**.
    
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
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
  --protection_status
    optional    array<string>    query    **Definition**: Specifies the protection status. 
    Multiple statuses can be used for query in the format of *protection_status=xxx&protection_status=xxx*.
    
    **Constraints**: N/A
    
    **Range**: 
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
    
    **Default value**: **nonProtection**
  --protocol
    optional    array<string>    query    **Definition**: Specifies the protocol used by the listener.
    Multiple protocols can be used for query in the format of *protocol=xxx&protocol=xxx*.
    
    **Constraints**: N/A
    
    [The value can be **TCP**, **UDP**, **HTTP**, **HTTPS**, **TERMINATED_HTTPS**, **QUIC**, **TLS**, or **IP**. **IP** is only available for listeners that will be added to gateway load balancers. **TERMINATED_HTTPS** is only available for listeners that will be added to shared load balancers.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    [The value can be **TCP**, **UDP**, **HTTP**, **HTTPS**, or **IP**. **IP** is only available for listeners that will be added to gateway load balancers.](tag:hws_eu)
    
    [The value can be **TCP**, **UDP**, **HTTP**, or **HTTPS**.](tag:hcso_dt)
    
    **Default value**: N/A
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --protocol_port
    optional    array<string>    query    **Definition**: Specifies the port used by the listener.
    
    Multiple ports can be used for query in the format of *protocol_port=xxx&protocol_port=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --proxy_protocol_enable
    optional    boolean    query    **Definition**: Specifies whether to enable the ProxyProtocol option to pass the source IP addresses of the clients to backend servers.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
  --ssl_early_data_enable
    optional    boolean    query    **Definition**: Specifies whether to enable zero round trip time resumption (0-RTT) for listeners.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
  --tls_ciphers_policy
    optional    array<string>    query    **Definition**: Specifies the security policy used by the listener. 
    
    Multiple security policies can be used for query in the format of *tls_ciphers_policy=xxx&tls_ciphers_policy=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --transparent_client_ip_enable
    optional    boolean    query    **Definition**: Specifies whether to pass source IP addresses of the clients to backend servers.
    
    [This parameter is only available for TCP or UDP listeners of shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm) 
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListListeners/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListListeners/v3 --skeleton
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
    "client_ca_tls_container_ref": [
      "value1"
    ],
    "client_timeout": [
      "value1"
    ],
    "connection_limit": [
      "value1"
    ],
    "default_pool_id": [
      "value1"
    ],
    "default_tls_container_ref": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enable_member_retry": true,
    "enhance_l7policy_enable": true,
    "enterprise_project_id": [
      "value1"
    ],
    "http2_enable": true,
    "id": [
      "value1"
    ],
    "include_recycle_bin": true,
    "keepalive_timeout": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_id": [
      "value1"
    ],
    "marker": "value",
    "member_address": [
      "value1"
    ],
    "member_device_id": [
      "value1"
    ],
    "member_instance_id": [
      "value1"
    ],
    "member_timeout": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "nat64_enable": true,
    "page_reverse": true,
    "protection_status": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "protocol_port": [
      "value1"
    ],
    "proxy_protocol_enable": true,
    "ssl_early_data_enable": true,
    "tls_ciphers_policy": [
      "value1"
    ],
    "transparent_client_ip_enable": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListListeners/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  listeners.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the listener.
    
    **Default value**: **true**
  listeners.[N].client_ca_tls_container_ref
    string    **Definition**: Specifies the ID of the CA certificate used by the listener. This parameter is available only when **type** is set to **client**.
    
    **Default value**: N/A
  listeners.[N].connection_limit
    integer    **Definition**: Specifies the maximum number of connections that the listener can establish with backend servers.
    
    **Range**: an integer greater than or equal to -1
  listeners.[N].created_at
    string    **Definition**: Specifies the time when the listener was created.
    
    **Range**: N/A
    
    The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*, for example, 2021-07-30T12:03:44Z.
  listeners.[N].default_pool_id
    string    **Definition**: Specifies the ID of the default backend server group of the listener. If there is no matched forwarding policy, requests will be routed to the default backend server group.
    
    **Range**: N/A
  listeners.[N].default_tls_container_ref
    string    **Definition**: Specifies the ID of the server certificate used by the listener.
    
    **Default value**: N/A
  listeners.[N].description
    string    **Definition**: Provides supplementary information about the listener.
    
    **Range**: N/A
  listeners.[N].http2_enable
    boolean    **Definition**: Specifies whether to allow clients to use HTTP/2 to communicate with the load balancer for higher access performance.
    However, the load balancer still uses HTTP/1.x to forward requests to the backend server.
    
    **Range**: N/A
  listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  listeners.[N].insert_headers.X-Forwarded-ELB-IP
    boolean    **Definition**: If **X-Forwarded-ELB-IP** is set to **true**, the load balancer EIP will be stored in the **X-Forwarded-ELB-IP** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-Port
    boolean    **Definition**: If **X-Forwarded-Port** is set to **true**, the listening port of the load balancer will be stored in the **X-Forwarded-Port** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-For-Port
    boolean    **Definition**: If **X-Forwarded-For-Port** is set to **true**, the source port of the client will be stored in the HTTP header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-Host
    boolean    **Definition**: If **X-Forwarded-Host** is set to **true**, the client host can be stored in the **X-Forwarded-Host** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-Proto
    boolean    **Definition**: If **X-Forwarded-Proto** is set to **true**, the listener protocol of the load balancer can be stored in the **X-Forwarded-Proto** header and passed to backend servers.
  listeners.[N].insert_headers.X-Real-IP
    boolean    **Definition**: If **X-Real-IP** is set to **true**, the client IP address can be stored in the **X-Real-IP** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-ELB-ID
    boolean    **Definition**: If **X-Forwarded-ELB-ID** is set to **true**, the load balancer ID can be stored in the **X-Forwarded-ELB-ID** header and passed to backend servers.
  listeners.[N].insert_headers.X-Nuwa-Trace
    boolean    **Definition**: If **X-Nuwa-Trace** is set to **true**, the timestamp can be stored in the **X-Nuwa-Trace** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-TLS-Certificate-ID
    boolean    **Definition**: If **X-Forwarded-TLS-Certificate-ID** is set to **true**, the certificate ID of the load balancer can be stored in the **X-Forwarded-TLS-Certificate-ID** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-TLS-Protocol
    boolean    **Definition**: If **X-Forwarded-TLS-Protocol** is set to **true**, the algorithm protocol of the load balancer can be stored in the **X-Forwarded-TLS-Protocol** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-TLS-Cipher
    boolean    **Definition**: If **X-Forwarded-TLS-Cipher** is set to **true**, the algorithm suite of the load balancer can be stored in the **X-Forwarded-TLS-Cipher** header and passed to backend servers.
  listeners.[N].insert_headers.X-Forwarded-TLS-Protocol-alias
    string    **Definition**: Specifies the name of the X-Forwarded-TLS-Protocol header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-TLS-Protocol** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-TLS-Cipher-alias
    string    **Definition**: Specifies the name of the X-Forwarded-TLS-Cipher header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-TLS-Cipher** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-For-Processing-Mode
    string    **Definition**: Specifies how the X-Forwarded-For header will be handled.
    - **append**: The IP address of the last hop will be included in the X-Forwarded-For header and sent to the backend server.
    - **remove**: The X-Forwarded-For header will be deleted before the request is sent to the backend server, regardless of whether the request carries the X-Forwarded-For header.
    - **preserve**: The existing X-Forwarded-For header will be retained in the request.
    
    **Constraints**: This parameter is available only for HTTP, HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **append**, **remove**, or **preserve**
    
    **Default value**: **append**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-subjectdn-enable
    boolean    **Definition**: Specifies whether to transfer the owner information of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-subjectdn header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-subjectdn-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-subjectdn header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-subjectdn-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Clientcert-issuerdn-enable
    boolean    **Definition**: Specifies whether to transfer the issuer information of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-issuerdn header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-issuerdn-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-issuerdn header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-issuerdn-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Clientcert-fingerprint-enable
    boolean    **Definition**: Specifies whether to transfer the fingerprint of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-fingerprint header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-fingerprint-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-fingerprint header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-fingerprint-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Clientcert-clientverify-enable
    boolean    **Definition**: Specifies whether to transfer the verification result of the client certificate that accesses the load balancer through the **X-Forwarded-Clientcert-clientverify** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-clientverify-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Clientcert-clientverify** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-clientverify-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Clientcert-serialnumber-enable
    boolean    **Definition**: Specifies whether to transfer the client certificate serial number through the **X-Forwarded-Clientcert-serialnumber** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-serialnumber-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Clientcert-serialnumber** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-serialnumber-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Clientcert-enable
    boolean    **Definition**: Specifies whether to transfer the client certificate content through the **X-Forwarded-Clientcert** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Clientcert** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, QUIC, and TLS listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Clientcert-ciphers-enable
    boolean    **Definition**: Specifies whether to transfer the TLS cipher suite supported by the client through the **X-Forwarded-Clientcert-ciphers** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-ciphers-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-ciphers header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-ciphers-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Clientcert-end-enable
    boolean    **Definition**: Specifies whether to transfer the client certificate expiration date through the **X-Forwarded-Clientcert-end** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Clientcert-end-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-end header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-end-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, QUIC, and TLS listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Tls-Alpn-Protocol-enable
    boolean    **Definition**: Specifies whether to use the X-Forwarded-Tls-Alpn-Protocol header to transfer the application protocol that the client and the load balancer negotiate to use during SSL handshakes.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Tls-Alpn-Protocol-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Tls-Alpn-Protocol header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Alpn-Protocol-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Tls-Sni-enable
    boolean    **Definition**: Specifies whether to transfer the domain name of the SNI certificate accessed by the client through the **X-Forwarded-Tls-Sni** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Tls-Sni-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Tls-Sni** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Sni-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja3-enable
    boolean    **Definition**: Specifies whether to transfer the Ja3 fingerprint of the client that accesses the load balancer through the **X-Forwarded-Tls-Ja3** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja3-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Tls-Ja3** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Ja3-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja4-enable
    boolean    **Definition**: Specifies whether to transfer the Ja4 fingerprint of the client that accesses the load balancer through the X-Forwarded-Tls-Ja4 header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listeners.[N].insert_headers.X-Forwarded-Tls-Ja4-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Tls-Ja4 header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Ja4-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listeners.[N].loadbalancers.[N].id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  listeners.[N].name
    string    **Definition**: Specifies the name of the listener. If you leave the listener name empty, you cannot locate it in the listener list and view its details.
    
    **Range**: N/A
  listeners.[N].project_id
    string    **Definition**: Specifies the ID of the project that the listener belongs to.
    
    **Range**: N/A
  listeners.[N].enterprise_project_id
    string    **Definition**: Specifies the enterprise project ID.
    
    **Range**: N/A
  listeners.[N].protocol
    string    **Definition**: Specifies the protocol of the listener.
    
    [**Range**: TCP, UDP, HTTP, HTTPS, TERMINATED_HTTPS, QUIC, IP, or TLS. IP is only available for listeners that will be added to gateway load balancers.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    [**Range**: The value can be **TCP**, **UDP**, **HTTP**, or **HTTPS**.](tag:hcso_dt)
    [**Range**: The value can be **TCP**, **UDP**, **HTTP**, **HTTPS**, or **IP**. **IP** is only available for listeners that will be added to gateway load balancers.](tag:hws_eu)
  listeners.[N].protocol_port
    integer    **Definition**: Specifies the port used by the listener.
    
    **Default value**: N/A
  listeners.[N].sni_container_refs.[N]
    array<string>    **Definition**: Specifies the IDs of SNI certificates (server certificates with domain names) used by the listener. 
    
    **Range**: N/A
  listeners.[N].sni_match_algo
    string    **Definition**: Specifies how wildcard domain name matches with the SNI certificates used by the listener.
    
    **Range**: **longest_suffix** indicates longest suffix match. **wildcard** indicates wildcard match.
  listeners.[N].tags.[N].key
    string    **Definition**: Specifies the tag key.
    
    **Range**: N/A
  listeners.[N].tags.[N].value
    string    **Definition**: Specifies the tag value.
    
    **Range**: N/A
  listeners.[N].updated_at
    string    **Definition**: Specifies the time when the listener was updated.
    
    **Range**: The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*, for example, 2021-07-30T12:03:44Z.
  listeners.[N].tls_ciphers_policy
    string    **Definition**: Specifies the security policy used by the listener.
    
    [**Range**: tls-1-0-inherit, tls-1-0, tls-1-1, tls-1-2, tls-1-2-strict, tls-1-2-fs, tls-1-0-with-1-3, tls-1-2-fs-with-1-3, hybrid-policy-1-0, or tls-1-2-strict-no-cbc. The default value is tls-1-2.](tag:hws,hws_hk,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**Range**: tls-1-0, tls-1-1, tls-1-2, or tls-1-2-strict. The default value is tls-1-2.](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [TLS 1.3 is not supported.](tag:tm,hws_eu,g42,hk_g42)
  listeners.[N].security_policy_id
    string    **Definition**: Specifies the ID of the custom security policy. 
    
    **Range**: N/A
  listeners.[N].enable_member_retry
    boolean    **Definition**: Specifies whether to enable health check retries for backend servers.
    
    **Range**: **true** indicates health check retries will be enabled. **false** indicates health check retries will be disabled.
  listeners.[N].keepalive_timeout
    integer    **Definition**: Specifies the idle timeout duration, in seconds. If the load balancer receives no requests within the idle timeout duration, it will disconnect the connection with the client and establish a new connection when there is a new request.
    
    **Range**:
    - For TCP and IP listeners, the value ranges from 10s to 4000s. The default value is 300s.
    - For HTTP, HTTPS, and TERMINATED_HTTPS listeners, the value ranges from 0s to 4000s. The default value is 60s.
  listeners.[N].client_timeout
    integer    **Definition**: Specifies the timeout duration for waiting for a response from a client, in seconds. There are two situations:
    - If the client fails to send a request header to the load balancer within the timeout duration, the request will be interrupted.
    - If the interval between two consecutive request bodies reaching the load balancer is greater than the timeout duration, the connection will be disconnected.
    
    **Range**: 1-300
  listeners.[N].member_timeout
    integer    **Definition**: Specifies the timeout duration for waiting for a response from a backend server, in seconds. If the backend server fails to respond after the timeout duration elapses, the load balancer will stop waiting and return HTTP 504 Gateway Timeout to the client.
    
    **Range**: 1-300
  listeners.[N].ipgroup.ipgroup_id
    string    **Definition**: Specifies the ID of the IP address group associated with the listener.
    This parameter is mandatory during creation and is optional during update.
    
    **Constraints**:
    The specified IP address group must exist, and the value cannot be **null**. Otherwise, the IP address group conflicts with **enable_ipgroup**.
  listeners.[N].ipgroup.enable_ipgroup
    boolean    **Definition**: Specifies whether access control is enabled.
    A listener with access control enabled can be directly deleted.
    
    **Range**:
    - **true**: Access control is enabled.
    - **false**: Access control is disabled.
  listeners.[N].ipgroup.type
    string    **Definition**: Specifies how access to the listener is controlled.
    
    **Range**:
    - **white**: A whitelist will be configured. Only IP addresses in the whitelist can access the listener.
    - **black**: A blacklist will be configured. IP addresses in the blacklist are not allowed to access the listener.
  listeners.[N].transparent_client_ip_enable
    boolean    **Definition**: Specifies whether to pass source IP addresses of the clients to backend servers. If it is enabled, the source IP addresses of the clients will be passed to the backend server.
    [This parameter applies only to TCP/UDP listeners added to a shared load balancer.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    **Range**:
    - TCP or UDP listeners of shared load balancers: The value can be **true** or **false**, and the default value is **false** if this parameter is not passed.
    - HTTP or HTTPS listeners of shared load balancers: The value can only be **true**, and the default value is **true** if this parameter is not passed.
    - All listeners of dedicated load balancers: The value can only be **true**, and the default value is **true** if this parameter is not passed.
  listeners.[N].proxy_protocol_enable
    boolean    **Definition**: Specifies whether to enable ProxyProtocol to pass the source IP addresses of the clients to backend servers. This parameter is available only for TLS listeners and does not take effect for other types of listeners.
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  listeners.[N].enhance_l7policy_enable
    boolean    **Definition**: Specifies whether to enable advanced forwarding. If advanced forwarding is enabled, more flexible forwarding policies and rules are supported. 
    
    The following scenarios are supported:
    - **action** can be set to **REDIRECT_TO_URL** (requests will be redirected to another URL) or **FIXED_RESPONSE** (a fixed response body will be returned to clients).
    - Parameters **priority**, **redirect_url_config**, and **fixed_response_config** can be specified in a forwarding policy.
    - **type** can be set to **METHOD**, **HEADER**, **QUERY_STRING**, or **SOURCE_IP** for a forwarding rule.
    - If **type** is set to **HOST_NAME** for a forwarding rule, the value of the forwarding rule supports wildcard asterisks (*).
    - Parameter **conditions** can be specified for forwarding rules.
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  listeners.[N].quic_config.quic_listener_id
    string    **Definition**: Specifies the ID of the QUIC listener.
    
    **Range**: N/A
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listeners.[N].quic_config.enable_quic_upgrade
    boolean    **Definition**: Specifies whether to enable QUIC upgrade. If this option is enabled, HTTPS listeners will be upgraded to QUIC listeners.
    
    **Range**:
    - **True**: Enable QUIC upgrade.
    - **False**: Disable QUIC upgrade.
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listeners.[N].protection_status
    string    **Definition**: Specifies the protection status.
    
    **Range**:
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
  listeners.[N].protection_reason
    string    **Definition**: Specifies why modification protection is enabled. 
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
  listeners.[N].gzip_enable
    boolean    **Definition**: Specifies whether to enable **gzip_enable** for a load balancer. 
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  listeners.[N].port_ranges.[N].start_port
    integer    **Definition**: Specifies the start port number.
    
    **Constraints**: N/A
    
    **Range**: 1-65535
    
    **Default value**: N/A
  listeners.[N].port_ranges.[N].end_port
    integer    **Definition**: Specifies the end port number. 
    
    **Constraints**: The value must be greater than or equal to the start port number.
    
    **Range**: 1-65535
    
    **Default value**: N/A
  listeners.[N].ssl_early_data_enable
    boolean    **Definition**: Specifies whether to enable zero round trip time resumption (0-RTT) for listeners.
    
    **Constraints**: This option can be configured only for HTTPS listeners and depends on the TLS 1.3 security policy protocols.
  listeners.[N].cps
    integer    **Definition**: Specifies the maximum number of new connections that a listener can handle per second. If the value is greater than the number defined in the load balancer flavors, the latter is used as the limit.
    
    **Range**: 0 to 1000000
  listeners.[N].connection
    integer    **Definition**: Specifies the maximum number of concurrent connections that a listener can handle per second. If the value is greater than the number defined in the load balancer flavors, the latter is used as the limit.
    
    **Range**: 0 to 1000000
  listeners.[N].nat64_enable
    boolean    **Definition**: Specifies whether to translate between IPv4 and IPv6 addresses. This option allows a client to access IPv4 or IPv6 backend servers by accessing the IPv4 or IPv6 address of a load balancer.
    
    **Range**:
    **true**: Enable **nat64_enable**.
    **false**: Disable **nat64_enable**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "listeners": [
    {
      "admin_state_up": true,
      "client_ca_tls_container_ref": null,
      "client_timeout": null,
      "connection_limit": -1,
      "created_at": "2019-04-02T00:12:32Z",
      "default_pool_id": null,
      "default_tls_container_ref": null,
      "description": "My listener update.",
      "http2_enable": true,
      "id": "0b11747a-b139-492f-9692-2df0b1c87193",
      "insert_headers": {
        "X-Forwarded-ELB-IP": true
      },
      "ipgroup": null,
      "keepalive_timeout": 300,
      "loadbalancers": [
        {
          "id": "098b2f68-af1c-41a9-8efd-69958722af62"
        }
      ],
      "member_timeout": null,
      "name": "My listener",
      "nat64_enable": false,
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protocol": "TCP",
      "protocol_port": 80,
      "quic_config": null,
      "sni_container_refs": [],
      "tags": [],
      "tls_ciphers_policy": "tls-1-2",
      "transparent_client_ip_enable": false,
      "updated_at": "2019-04-02T17:43:46Z"
    },
    {
      "admin_state_up": true,
      "client_ca_tls_container_ref": "7875ccb4c6b44cdb90ab2ab89892ab71",
      "client_timeout": 60,
      "connection_limit": -1,
      "created_at": "2019-03-22T23:37:14Z",
      "default_pool_id": "5e7e0175-d5d5-4f37-bfba-88a9524ad20b",
      "default_tls_container_ref": "ad9b123e858d4652b80e89b9941e49a4",
      "description": null,
      "http2_enable": false,
      "id": "0b455839-3ea7-4bac-ad26-35bf22f96ea4",
      "insert_headers": {
        "X-Forwarded-ELB-IP": true
      },
      "ipgroup": null,
      "keepalive_timeout": 15,
      "loadbalancers": [
        {
          "id": "309a0f61-0b62-45f2-97d1-742f3434338e"
        }
      ],
      "member_timeout": 60,
      "name": "listener-test",
      "nat64_enable": false,
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protocol": "TERMINATED_HTTPS",
      "protocol_port": 86,
      "quic_config": null,
      "sni_container_refs": [
        "7f41c96223d34ebaa3c8e836b6625ec0"
      ],
      "tags": [],
      "tls_ciphers_policy": "tls-1-2",
      "transparent_client_ip_enable": false,
      "updated_at": "2019-03-22T23:37:14Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "0b455839-3ea7-4bac-ad26-35bf22f96ea4",
    "previous_marker": "0b11747a-b139-492f-9692-2df0b1c87193"
  },
  "request_id": "774640ee-6863-4de3-8156-aff16f51a087"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
