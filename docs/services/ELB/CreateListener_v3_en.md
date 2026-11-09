# CreateListener

This API is used to add a listener to a shared or dedicated load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/listeners`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --listener.loadbalancer_id
    required    string    body    **Definition**: Specifies the ID of the load balancer that the listener is added to.
    
    **Constraints**: A listener can be added to only one load balancer.
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener.protocol
    required    string    body    **Definition**: Specifies the protocol of the listener.
    
    [**Constraints**:
    - Protocol used by HTTPS listeners added to a shared load balancer can only be set to **TERMINATED_HTTPS**. If **HTTPS** is passed, the value will be automatically changed to **TERMINATED_HTTPS**.
    - Protocol used by HTTPS listeners added to a dedicated load balancer can only be set to **HTTPS**. If **TERMINATED_HTTPS** is passed, the value will be automatically changed to **HTTPS**.
    
    **Range**: TCP, UDP, HTTP, HTTPS, TERMINATED_HTTPS, QUIC, IP, or TLS. IP is only available for listeners that will be added to gateway load balancers.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    [**Constraints**: N/A
    
    **Range**: TCP, UDP, HTTP, or HTTPS.](tag:hcso_dt)
    [**Constraints**: N/A
    
    **Range**: TCP, UDP, IP, HTTP, or HTTPS. IP is only available for listeners that will be added to gateway load balancers.](tag:hws_eu)
    
    **Default value**: N/A
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the listener.
    
    **Constraints**: The value can only be **true**.
    
    **Range**: **true** indicates the listener is in use.
    
    **Default value**: **true**
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --listener.client_ca_tls_container_ref
    optional    string    body    **Definition**: Specifies the ID of the CA certificate used by the listener.
    
    **Constraints**:
    - This parameter is available only when **type** is set to **client**.
    - This parameter is not available if the listener protocol is **QUIC**.
    - To enable mutual authentication, both **client_ca_tls_container_ref** and **default_tls_container_ref** are required.
    
    **Range**: N/A
    
    **Default value**: N/A
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.client_timeout
    optional    integer    body    **Definition**: Specifies the timeout duration for waiting for a response from a client, in seconds. There are two situations:
    - If the client fails to send a request header to the load balancer within the timeout duration, the request will be interrupted.
    - If the interval between two consecutive request bodies reaching the load balancer is greater than the timeout duration, the connection will be disconnected.
    
    **Constraints**: This parameter is available only for HTTP and HTTPS listeners.
    
    **Range**: 1-300s
    
    **Default value**: 60s
  --listener.connection
    optional    integer    body    **Definition**: Specifies the maximum number of concurrent connections that a listener can handle per second.
    
    **Constraints**: If the value is greater than the number defined in the load balancer flavors, the latter is used as the limit.
    
    **Range**: 0 to 1000000
    
    **Default value**: **0**, indicating that the number is not limited.
  --listener.cps
    optional    integer    body    **Definition**: Specifies the maximum number of new connections that a listener can handle per second.
    
    **Constraints**: If the value is greater than the number defined in the load balancer flavors, the latter is used as the limit.
    
    **Range**: 0 to 1000000
    
    **Default value**: **0**, indicating that the number is not limited.
  --listener.default_pool_id
    optional    string    body    **Definition**: Specifies the ID of the default backend server group of the listener. If there is no matched forwarding policy, requests will be routed to the default backend server group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener.default_tls_container_ref
    optional    string    body    **Definition**: Specifies the ID of the server certificate used by the listener.
    
    **Constraints**: 
    - **type** must be **server**.
    - This parameter is mandatory when the listener protocol is HTTPS, TLS, or QUIC.
    - Both **client_ca_tls_container_ref** and **default_tls_container_ref** are required for mutual authentication. Only **default_tls_container_ref** is required for one-way authentication.
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener.description
    optional    string    body    **Definition**: Provides supplementary information about the listener.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener.enable_member_retry
    optional    boolean    body    **Definition**: Specifies whether to enable health check retries for backend servers.
    
    [**Constraints**:
    - If a shared load balancer is associated, this parameter is available only when **protocol** is set to **HTTP** or **TERMINATED_HTTPS**.
    - If a dedicated load balancer is associated, this parameter is available only when **protocol** is set to **HTTP**, **HTTPS**, or **QUIC**.
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    [**Constraints**:
    - This parameter is available only when **protocol** is set to **HTTP** or **HTTPS**.](tag:hws_eu,hcso_dt)
    
    **Range**: **true** indicates health check retries will be enabled. **false** indicates health check retries will be disabled. 
    
    **Default value**: **true**
    
    [QUIC is not supported.](tag:tm,dt)
  --listener.enhance_l7policy_enable
    optional    boolean    body    **Definition**: Specifies whether to enable advanced forwarding. If advanced forwarding is enabled, more flexible forwarding policies and rules are supported. 
    
    The following scenarios are supported:
    - **action** can be set to **REDIRECT_TO_URL** (requests will be redirected to another URL) or **FIXED_RESPONSE** (a fixed response body will be returned to clients).
    - Parameters **priority**, **redirect_url_config**, and **fixed_response_config** can be specified in a forwarding policy.
    - **type** can be set to **METHOD**, **HEADER**, **QUERY_STRING**, or **SOURCE_IP** for a forwarding rule.
    - If **type** is set to **HOST_NAME** for a forwarding rule, the value of the forwarding rule supports wildcard asterisks (*).
    - Parameter **conditions** can be specified for forwarding rules.
    
    **Constraints**:
    - Advanced forwarding cannot be disabled once it is enabled.
    - If advanced forwarding is enabled, forwarding policy priorities are defined by **priority**. The priorities are not automatically sorted. For details, see the description of the **priority** parameter in the forwarding policy.
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: **false** 
    
    [The default value is **true** in CN Southwest-Guiyang1 and CN South-Guangzhou.](tag:hws)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --listener.gzip_enable
    optional    boolean    body    **Definition**: Specifies whether to enable **gzip_enable** for a load balancer. 
    
    [**Constraints**: This parameter can be configured only for HTTP and HTTPS listeners.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
    [**Constraints**: This parameter can be configured only for HTTP, HTTPS, and QUIC listeners.](tag:hws,hws_hk,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,ocb,ctc,cmcc,ct,sbc,hws_ocb,hk_sbc)
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: **false**
  --listener.http2_enable
    optional    boolean    body    **Definition**: Specifies whether to allow clients to use HTTP/2 to communicate with the load balancer for higher access performance.
    However, the load balancer still uses HTTP/1.x to forward requests to backend servers.
    
    **Constraints**:
    - This parameter is valid only for HTTPS listeners.
    - This parameter is not available for QUIC listeners and the response is fixed at **true**.
    - You can configure this parameter for listeners with other protocols, but it will not take effect.
    
    **Range**: 
    - **true**: Enable this option.
    - **false**: Disable this option.
    
    **Default value**: **false**
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.id
    optional    string    body    **Definition**: Specifies the listener ID.
    
    **Constraints**: This parameter is unsupported. Please do not use it.
  --listener.insert_headers.X-Forwarded-Clientcert-alias
    optional    string    body    **Definition**: Specifies the name of the **X-Forwarded-Clientcert** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, QUIC, and TLS listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-ciphers-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-Clientcert-ciphers header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-ciphers-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-ciphers-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the TLS cipher suite supported by the client through the **X-Forwarded-Clientcert-ciphers** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Clientcert-clientverify-alias
    optional    string    body    **Definition**: Specifies the name of the **X-Forwarded-Clientcert-clientverify** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-clientverify-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-clientverify-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the verification result of the client certificate that accesses the load balancer through the **X-Forwarded-Clientcert-clientverify** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Clientcert-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the client certificate content through the **X-Forwarded-Clientcert** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Clientcert-end-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-Clientcert-end header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-end-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, QUIC, and TLS listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-end-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the client certificate expiration date through the **X-Forwarded-Clientcert-end** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Clientcert-fingerprint-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-Clientcert-fingerprint header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-fingerprint-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-fingerprint-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the fingerprint of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-fingerprint header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Clientcert-issuerdn-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-Clientcert-issuerdn header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-issuerdn-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-issuerdn-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the issuer information of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-issuerdn header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Clientcert-serialnumber-alias
    optional    string    body    **Definition**: Specifies the name of the **X-Forwarded-Clientcert-serialnumber** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-serialnumber-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-serialnumber-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the client certificate serial number through the **X-Forwarded-Clientcert-serialnumber** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Clientcert-subjectdn-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-Clientcert-subjectdn header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-subjectdn-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Clientcert-subjectdn-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the owner information of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-subjectdn header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-ELB-ID
    optional    boolean    body    **Definition**: If **X-Forwarded-ELB-ID** is set to **true**, the load balancer ID can be stored in the **X-Forwarded-ELB-ID** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-ELB-IP
    optional    boolean    body    **Definition**: If **X-Forwarded-ELB-IP** is set to **true**, the load balancer EIP will be stored in the **X-Forwarded-ELB-IP** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-For-Port
    optional    boolean    body    **Definition**: If **X-Forwarded-For-Port** is set to **true**, the source port of the client will be stored in the HTTP header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-For-Processing-Mode
    optional    string    body    **Definition**: Specifies how the X-Forwarded-For header will be handled.
    - **append**: The IP address of the last hop will be included in the X-Forwarded-For header and sent to the backend server.
    - **remove**: The X-Forwarded-For header will be deleted before the request is sent to the backend server, regardless of whether the request carries the X-Forwarded-For header.
    - **preserve**: The existing X-Forwarded-For header will be retained in the request.
    
    **Constraints**: This parameter is available only for HTTP, HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **append**, **remove**, or **preserve**
    
    **Default value**: **append**
  --listener.insert_headers.X-Forwarded-Host
    optional    boolean    body    **Definition**: If **X-Forwarded-Host** is set to **true**, the client host can be stored in the **X-Forwarded-Host** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-Port
    optional    boolean    body    **Definition**: If **X-Forwarded-Port** is set to **true**, the listening port of the load balancer will be stored in the **X-Forwarded-Port** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-Proto
    optional    boolean    body    **Definition**: If **X-Forwarded-Proto** is set to **true**, the listener protocol of the load balancer can be stored in the **X-Forwarded-Proto** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-TLS-Certificate-ID
    optional    boolean    body    **Definition**: If **X-Forwarded-TLS-Certificate-ID** is set to **true**, the certificate ID of the load balancer can be stored in the **X-Forwarded-TLS-Certificate-ID** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-TLS-Cipher
    optional    boolean    body    **Definition**: If **X-Forwarded-TLS-Cipher** is set to **true**, the algorithm suite of the load balancer can be stored in the **X-Forwarded-TLS-Cipher** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-TLS-Cipher-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-TLS-Cipher header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-TLS-Cipher** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-TLS-Protocol
    optional    boolean    body    **Definition**: If **X-Forwarded-TLS-Protocol** is set to **true**, the algorithm protocol of the load balancer can be stored in the **X-Forwarded-TLS-Protocol** header and passed to backend servers.
  --listener.insert_headers.X-Forwarded-TLS-Protocol-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-TLS-Protocol header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-TLS-Protocol** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-Tls-Alpn-Protocol header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Alpn-Protocol-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-enable
    optional    boolean    body    **Definition**: Specifies whether to use the X-Forwarded-Tls-Alpn-Protocol header to transfer the application protocol that the client and the load balancer negotiate to use during SSL handshakes.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Tls-Ja3-alias
    optional    string    body    **Definition**: Specifies the name of the **X-Forwarded-Tls-Ja3** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Ja3-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Tls-Ja3-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the Ja3 fingerprint of the client that accesses the load balancer through the **X-Forwarded-Tls-Ja3** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Tls-Ja4-alias
    optional    string    body    **Definition**: Specifies the name of the X-Forwarded-Tls-Ja4 header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Ja4-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Tls-Ja4-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the Ja4 fingerprint of the client that accesses the load balancer through the X-Forwarded-Tls-Ja4 header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Forwarded-Tls-Sni-alias
    optional    string    body    **Definition**: Specifies the name of the **X-Forwarded-Tls-Sni** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Sni-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  --listener.insert_headers.X-Forwarded-Tls-Sni-enable
    optional    boolean    body    **Definition**: Specifies whether to transfer the domain name of the SNI certificate accessed by the client through the **X-Forwarded-Tls-Sni** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.insert_headers.X-Nuwa-Trace
    optional    boolean    body    **Definition**: If **X-Nuwa-Trace** is set to **true**, the timestamp can be stored in the **X-Nuwa-Trace** header and passed to backend servers.
  --listener.insert_headers.X-Real-IP
    optional    boolean    body    **Definition**: If **X-Real-IP** is set to **true**, the client IP address can be stored in the **X-Real-IP** header and passed to backend servers.
  --listener.ipgroup.enable_ipgroup
    optional    boolean    body    **Definition**: Specifies whether to enable access control.
    
    **Constraints**: N/A
    
    **Range**:
    - **true** (default): Enable access control.
    - **false**: Disable access control.
    
    **Default value**: N/A
  --listener.ipgroup.ipgroup_id
    optional    string    body    **Definition**: Specifies the ID of the IP address group associated with the listener.
    
    **Constraints**:
    - If **ip_list** is set to an empty array **[]** and **type** to **whitelist**, no IP addresses are allowed to access the listener. 
    - If **ip_list** is set to an empty array **[]** and **type** to **blacklist**, any IP address is allowed to access the listener.
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener.ipgroup.type
    optional    string    body    **Definition**: Specifies how access to the listener is controlled.
    
    **Constraints**: N/A
    
    **Range**:
    - **white**: A whitelist will be configured. Only IP addresses in the whitelist can access the listener.
    - **black**: A blacklist will be configured. IP addresses in the blacklist are not allowed to access the listener.
    
    **Default value**: **white**
  --listener.keepalive_timeout
    optional    integer    body    **Definition**: Specifies the idle timeout duration, in seconds. If the load balancer receives no requests within the idle timeout duration, it will disconnect the connection with the client and establish a new connection when there is a new request.
    
    **Constraints**: This parameter is not supported by UDP listeners of shared load balancers.
    
    **Range**:
    - For TCP, UDP and IP listeners, the value ranges from 10s to 4000s. The default value is 300s.
    - For HTTP, HTTPS, and TERMINATED_HTTPS listeners, the value ranges from 0s to 4000s. The default value is 60s.
    
    **Default value**: N/A
  --listener.member_timeout
    optional    integer    body    **Definition**: Specifies the timeout duration for waiting for a response from a backend server, in seconds. If the backend server fails to respond after the timeout duration elapses, the load balancer will stop waiting and return HTTP 504 Gateway Timeout to the client.
    
    **Constraints**: This parameter is available only for HTTP and HTTPS listeners.
    
    **Range**: 1-300s
    
    **Default value**: 60s
  --listener.name
    optional    string    body    **Definition**: Specifies the name of the listener.
    
    Note: If you leave the listener name empty, you cannot locate it in the listener list and view its details.
    
    **Range**: The value can contain 0 to 255 characters.
    
    **Default value**: N/A
  --listener.nat64_enable
    optional    boolean    body    **Definition**: Specifies whether to translate between IPv4 and IPv6 addresses. This option allows a client to access IPv4 or IPv6 backend servers by accessing the IPv4 or IPv6 address of a load balancer.
    
    **Constraints**: This option can only be enabled for TCP and UDP listeners. **nat64_enable** is mutually exclusive with **transparent_client_ip_enable**.
    
    **Range**:
    - **true**: Enable **nat64_enable**.
    - **false**: Disable **nat64_enable**.
    
    **Default value**: **false**
  --listener.port_ranges.[N].end_port
    optional    integer    body    **Definition**: Specifies the end port number. 
    
    **Constraints**: The value must be greater than or equal to the start port number.
    
    **Range**: 1-65535
    
    **Default value**: N/A
  --listener.port_ranges.[N].start_port
    optional    integer    body    **Definition**: Specifies the start port number.
    
    **Constraints**: N/A
    
    **Range**: 1-65535
    
    **Default value**: N/A
  --listener.project_id
    optional    string    body    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Constraints**: N/A
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
    
    **Default value**: N/A
    
    > This parameter is invalid. The project ID in the URL is used.
  --listener.protection_reason
    optional    string    body    **Definition**: Specifies why modification protection is enabled.
    
    **Constraints**: This parameter is valid only when **protection_status** is set to **consoleProtection**.
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
    
    **Default value**: N/A
  --listener.protection_status
    optional    string    body    **Definition**: Specifies the protection status.
    
    **Constraints**: N/A
    
    **Range**:
    + **nonProtection** (default): The resource is not protected.
    + **consoleProtection**: Modifications are not allowed on the console.
    
    **Default value**: N/A
  --listener.protocol_port
    optional    integer    body    **Definition**: Specifies the port used by the listener.
    
    **Constraints**:
    - QUIC listeners cannot use port 4789, and cannot use the same port as UDP listeners.
    - If this parameter is set to **0**, **port_ranges** is required.
    [- The port of HTTP or TERMINATED_HTTPS listeners added to a shared load balancer cannot be 21.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    **Range**: 0 to 65535
    
    **Default value**: N/A
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.proxy_protocol_enable
    optional    boolean    body    **Definition**: Specifies whether to enable ProxyProtocol to pass the source IP addresses of the clients to backend servers.
    
    **Constraints**: This parameter is available only for TLS listeners and does not take effect for other types of listeners.
    
    **Range**: N/A
    
    **Default value**: N/A
  --listener.quic_config.enable_quic_upgrade
    optional    boolean    body    **Definition**: Specifies whether to enable QUIC upgrade. If this option is enabled, HTTPS listeners will be upgraded to QUIC listeners.
    
    **Constraints**: N/A
    
    **Range**:
    - **True**: Enable QUIC upgrade.
    - **False**: Disable QUIC upgrade.
    
    **Default value**: **false**
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.quic_config.quic_listener_id
    optional    string    body    **Definition**: Specifies the ID of the QUIC listener.
    
    **Constraints**: The listener specified by **quic_listener_id** must exist. The listener protocol must be **QUIC** and cannot be set to **null**. Otherwise, it will conflict with **enable_quic_upgrade**.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.security_policy_id
    optional    string    body    **Definition**: Specifies the ID of the custom security policy. 
    
    [**Constraints**:
    - This parameter is available only for HTTPS listeners added to a dedicated load balancer.
    - This parameter is not available for QUIC listeners.
    - If both **security_policy_id** and **tls_ciphers_policy** are specified, only **security_policy_id** takes effect.
    - The encryption suite priority from highest to lowest is ECC suite, RSA suite, and finally TLS 1.3 suite (supporting both ECC and RSA).](tag:hws,hws_hk,hws_eu,g42,hk_g42,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**Constraints**: This parameter takes effect only for HTTPS listeners.](tag:hcso_dt)
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [TLS 1.3 is not supported.](tag:tm,hws_eu,g42,hk_g42)
    
    [QUIC is not supported.](tag:tm,dt)
  --listener.sni_container_refs.[N]
    optional    array<string>    body    **Definition**: Specifies the IDs of SNI certificates (server certificates with domain names) used by the listener.
    
    **Constraints**:
    - QUIC listeners support only RSA certificates.
    - Each domain name of an SNI certificate must be unique.
    - The total number of domain names of all SNI certificates cannot exceed 200.
    
    **Range**: 0 to 50
    
    **Default value**: N/A
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  --listener.sni_match_algo
    optional    string    body    **Definition**: Specifies how wildcard domain name matches with the SNI certificates used by the listener.
    
    **Constraints**: N/A
    
    **Range**:
    - **longest_suffix**: indicates longest suffix match.
    - **wildcard**: indicates wildcard match.
    
    **Default value**: **wildcard**
  --listener.ssl_early_data_enable
    optional    boolean    body    **Definition**: Specifies whether to enable zero round trip time resumption (0-RTT) for listeners.
    
    **Constraints**: This option can be configured only for HTTPS listeners and depends on the TLS 1.3 security policy protocols. If **ssl_early_data** is set to **true**, there may be replay attacks.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  --listener.tags.[N].key
    optional    string    body    **Definition**: Specifies the tag key.
    
    **Range**: N/A
  --listener.tags.[N].value
    optional    string    body    **Definition**: Specifies the tag value.
    
    **Range**: N/A
  --listener.tls_ciphers_policy
    optional    string    body    **Definition**: Specifies the security policy used by the listener.
    
    [**Constraints**:
    - This parameter is available only for HTTPS listeners added to a dedicated load balancer.
    - This parameter is not available for QUIC listeners.
    - If both **security_policy_id** and **tls_ciphers_policy** are specified, only **security_policy_id** takes effect.
    - The encryption suite priority from the highest to lowest is ECC suite, RSA suite, and finally TLS 1.3 suite (supporting both ECC and RSA).
    ](tag:hws,hws_hk,hws_eu,g42,hk_g42,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**Constraints**: This parameter takes effect only for HTTPS listeners.](tag:hcso_dt)
    
    [**Range**: tls-1-0-inherit, tls-1-0, tls-1-1, tls-1-2, tls-1-2-strict, tls-1-2-fs, tls-1-0-with-1-3, tls-1-2-fs-with-1-3, hybrid-policy-1-0, or tls-1-2-strict-no-cbc. The default value is tls-1-2.](tag:hws,hws_hk,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**Range**: tls-1-0, tls-1-1, tls-1-2, or tls-1-2-strict. The default value is tls-1-2.](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [TLS 1.3 is not supported.](tag:tm,hws_eu,g42,hk_g42)
    [QUIC is not supported.](tag:tm,dt)
    
    **Default value**: N/A
  --listener.transparent_client_ip_enable
    optional    boolean    body    **Definition**: Specifies whether to pass source IP addresses of the clients to backend servers.
    
    [**Constraints**:
    - This parameter is available only for TCP and UDP listeners of shared load balancers.
    - If this function is enabled, the load balancer communicates with backend servers using client IP addresses.
    - If this function is enabled, a server cannot serve as both a backend server and a client.
    - If this function is enabled, the backend server specifications cannot be changed.
    
    **Range**:
    - TCP or UDP listeners of shared load balancers: The value can be **true** or **false**, and the default value is **false** if this parameter is not passed.
    - HTTP or HTTPS listeners of shared load balancers: The value can only be **true**, and the default value is **true** if this parameter is not passed.
    - All listeners of dedicated load balancers: The value can only be **true**, and the default value is **true** if this parameter is not passed.
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    [**Constraints**: The value can only be **true**. The default value is **true** if this parameter is not passed.](tag:hws_eu,hcso_dt)
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateListener/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateListener/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "listener": {
      "admin_state_up": true,
      "client_ca_tls_container_ref": "string",
      "client_timeout": 0,
      "connection": 0,
      "cps": 0,
      "default_pool_id": "string",
      "default_tls_container_ref": "string",
      "description": "string",
      "enable_member_retry": true,
      "enhance_l7policy_enable": true,
      "gzip_enable": true,
      "http2_enable": true,
      "id": "string",
      "insert_headers": {
        "X-Forwarded-Clientcert-alias": "string",
        "X-Forwarded-Clientcert-ciphers-alias": "string",
        "X-Forwarded-Clientcert-ciphers-enable": true,
        "X-Forwarded-Clientcert-clientverify-alias": "string",
        "X-Forwarded-Clientcert-clientverify-enable": true,
        "X-Forwarded-Clientcert-enable": true,
        "X-Forwarded-Clientcert-end-alias": "string",
        "X-Forwarded-Clientcert-end-enable": true,
        "X-Forwarded-Clientcert-fingerprint-alias": "string",
        "X-Forwarded-Clientcert-fingerprint-enable": true,
        "X-Forwarded-Clientcert-issuerdn-alias": "string",
        "X-Forwarded-Clientcert-issuerdn-enable": true,
        "X-Forwarded-Clientcert-serialnumber-alias": "string",
        "X-Forwarded-Clientcert-serialnumber-enable": true,
        "X-Forwarded-Clientcert-subjectdn-alias": "string",
        "X-Forwarded-Clientcert-subjectdn-enable": true,
        "X-Forwarded-ELB-ID": true,
        "X-Forwarded-ELB-IP": true,
        "X-Forwarded-For-Port": true,
        "X-Forwarded-For-Processing-Mode": "**append**, **remove**, or **preserve**",
        "X-Forwarded-Host": true,
        "X-Forwarded-Port": true,
        "X-Forwarded-Proto": true,
        "X-Forwarded-TLS-Certificate-ID": true,
        "X-Forwarded-TLS-Cipher": true,
        "X-Forwarded-TLS-Cipher-alias": "string",
        "X-Forwarded-TLS-Protocol": true,
        "X-Forwarded-TLS-Protocol-alias": "string",
        "X-Forwarded-Tls-Alpn-Protocol-alias": "string",
        "X-Forwarded-Tls-Alpn-Protocol-enable": true,
        "X-Forwarded-Tls-Ja3-alias": "string",
        "X-Forwarded-Tls-Ja3-enable": true,
        "X-Forwarded-Tls-Ja4-alias": "string",
        "X-Forwarded-Tls-Ja4-enable": true,
        "X-Forwarded-Tls-Sni-alias": "string",
        "X-Forwarded-Tls-Sni-enable": true,
        "X-Nuwa-Trace": true,
        "X-Real-IP": true
      },
      "ipgroup": {
        "enable_ipgroup": true,
        "ipgroup_id": "string",
        "type": "white"
      },
      "keepalive_timeout": 0,
      "loadbalancer_id": "string",
      "member_timeout": 0,
      "name": "string",
      "nat64_enable": true,
      "port_ranges": [
        {
          "end_port": 0,
          "start_port": 0
        }
      ],
      "project_id": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "protocol": "string",
      "protocol_port": 0,
      "proxy_protocol_enable": true,
      "quic_config": {
        "enable_quic_upgrade": true,
        "quic_listener_id": "string"
      },
      "security_policy_id": "string",
      "sni_container_refs": [
        {}
      ],
      "sni_match_algo": "string",
      "ssl_early_data_enable": true,
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tls_ciphers_policy": "string",
      "transparent_client_ip_enable": true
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
hcloud ELB CreateListener/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  listener.admin_state_up
    boolean    **Definition**: Specifies the administrative status of the listener.
    
    **Default value**: **true**
  listener.client_ca_tls_container_ref
    string    **Definition**: Specifies the ID of the CA certificate used by the listener. This parameter is available only when **type** is set to **client**.
    
    **Default value**: N/A
  listener.connection_limit
    integer    **Definition**: Specifies the maximum number of connections that the listener can establish with backend servers.
    
    **Range**: an integer greater than or equal to -1
  listener.created_at
    string    **Definition**: Specifies the time when the listener was created.
    
    **Range**: N/A
    
    The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*, for example, 2021-07-30T12:03:44Z.
  listener.default_pool_id
    string    **Definition**: Specifies the ID of the default backend server group of the listener. If there is no matched forwarding policy, requests will be routed to the default backend server group.
    
    **Range**: N/A
  listener.default_tls_container_ref
    string    **Definition**: Specifies the ID of the server certificate used by the listener.
    
    **Default value**: N/A
  listener.description
    string    **Definition**: Provides supplementary information about the listener.
    
    **Range**: N/A
  listener.http2_enable
    boolean    **Definition**: Specifies whether to allow clients to use HTTP/2 to communicate with the load balancer for higher access performance.
    However, the load balancer still uses HTTP/1.x to forward requests to the backend server.
    
    **Range**: N/A
  listener.id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  listener.insert_headers.X-Forwarded-ELB-IP
    boolean    **Definition**: If **X-Forwarded-ELB-IP** is set to **true**, the load balancer EIP will be stored in the **X-Forwarded-ELB-IP** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-Port
    boolean    **Definition**: If **X-Forwarded-Port** is set to **true**, the listening port of the load balancer will be stored in the **X-Forwarded-Port** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-For-Port
    boolean    **Definition**: If **X-Forwarded-For-Port** is set to **true**, the source port of the client will be stored in the HTTP header and passed to backend servers.
  listener.insert_headers.X-Forwarded-Host
    boolean    **Definition**: If **X-Forwarded-Host** is set to **true**, the client host can be stored in the **X-Forwarded-Host** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-Proto
    boolean    **Definition**: If **X-Forwarded-Proto** is set to **true**, the listener protocol of the load balancer can be stored in the **X-Forwarded-Proto** header and passed to backend servers.
  listener.insert_headers.X-Real-IP
    boolean    **Definition**: If **X-Real-IP** is set to **true**, the client IP address can be stored in the **X-Real-IP** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-ELB-ID
    boolean    **Definition**: If **X-Forwarded-ELB-ID** is set to **true**, the load balancer ID can be stored in the **X-Forwarded-ELB-ID** header and passed to backend servers.
  listener.insert_headers.X-Nuwa-Trace
    boolean    **Definition**: If **X-Nuwa-Trace** is set to **true**, the timestamp can be stored in the **X-Nuwa-Trace** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-TLS-Certificate-ID
    boolean    **Definition**: If **X-Forwarded-TLS-Certificate-ID** is set to **true**, the certificate ID of the load balancer can be stored in the **X-Forwarded-TLS-Certificate-ID** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-TLS-Protocol
    boolean    **Definition**: If **X-Forwarded-TLS-Protocol** is set to **true**, the algorithm protocol of the load balancer can be stored in the **X-Forwarded-TLS-Protocol** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-TLS-Cipher
    boolean    **Definition**: If **X-Forwarded-TLS-Cipher** is set to **true**, the algorithm suite of the load balancer can be stored in the **X-Forwarded-TLS-Cipher** header and passed to backend servers.
  listener.insert_headers.X-Forwarded-TLS-Protocol-alias
    string    **Definition**: Specifies the name of the X-Forwarded-TLS-Protocol header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-TLS-Protocol** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-TLS-Cipher-alias
    string    **Definition**: Specifies the name of the X-Forwarded-TLS-Cipher header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-TLS-Cipher** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-For-Processing-Mode
    string    **Definition**: Specifies how the X-Forwarded-For header will be handled.
    - **append**: The IP address of the last hop will be included in the X-Forwarded-For header and sent to the backend server.
    - **remove**: The X-Forwarded-For header will be deleted before the request is sent to the backend server, regardless of whether the request carries the X-Forwarded-For header.
    - **preserve**: The existing X-Forwarded-For header will be retained in the request.
    
    **Constraints**: This parameter is available only for HTTP, HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **append**, **remove**, or **preserve**
    
    **Default value**: **append**
  listener.insert_headers.X-Forwarded-Clientcert-subjectdn-enable
    boolean    **Definition**: Specifies whether to transfer the owner information of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-subjectdn header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-subjectdn-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-subjectdn header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-subjectdn-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Clientcert-issuerdn-enable
    boolean    **Definition**: Specifies whether to transfer the issuer information of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-issuerdn header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-issuerdn-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-issuerdn header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-issuerdn-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Clientcert-fingerprint-enable
    boolean    **Definition**: Specifies whether to transfer the fingerprint of the client certificate that accesses the load balancer through the X-Forwarded-Clientcert-fingerprint header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-fingerprint-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-fingerprint header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-fingerprint-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Clientcert-clientverify-enable
    boolean    **Definition**: Specifies whether to transfer the verification result of the client certificate that accesses the load balancer through the **X-Forwarded-Clientcert-clientverify** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-clientverify-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Clientcert-clientverify** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-clientverify-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Clientcert-serialnumber-enable
    boolean    **Definition**: Specifies whether to transfer the client certificate serial number through the **X-Forwarded-Clientcert-serialnumber** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-serialnumber-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Clientcert-serialnumber** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-serialnumber-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Clientcert-enable
    boolean    **Definition**: Specifies whether to transfer the client certificate content through the **X-Forwarded-Clientcert** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Clientcert** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, QUIC, and TLS listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Clientcert-ciphers-enable
    boolean    **Definition**: Specifies whether to transfer the TLS cipher suite supported by the client through the **X-Forwarded-Clientcert-ciphers** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-ciphers-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-ciphers header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-ciphers-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Clientcert-end-enable
    boolean    **Definition**: Specifies whether to transfer the client certificate expiration date through the **X-Forwarded-Clientcert-end** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Clientcert-end-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Clientcert-end header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Clientcert-end-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, QUIC, and TLS listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-enable
    boolean    **Definition**: Specifies whether to use the X-Forwarded-Tls-Alpn-Protocol header to transfer the application protocol that the client and the load balancer negotiate to use during SSL handshakes.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Tls-Alpn-Protocol-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Tls-Alpn-Protocol header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Alpn-Protocol-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Tls-Sni-enable
    boolean    **Definition**: Specifies whether to transfer the domain name of the SNI certificate accessed by the client through the **X-Forwarded-Tls-Sni** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Tls-Sni-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Tls-Sni** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Sni-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Tls-Ja3-enable
    boolean    **Definition**: Specifies whether to transfer the Ja3 fingerprint of the client that accesses the load balancer through the **X-Forwarded-Tls-Ja3** header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Tls-Ja3-alias
    string    **Definition**: Specifies the name of the **X-Forwarded-Tls-Ja3** header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Ja3-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.insert_headers.X-Forwarded-Tls-Ja4-enable
    boolean    **Definition**: Specifies whether to transfer the Ja4 fingerprint of the client that accesses the load balancer through the X-Forwarded-Tls-Ja4 header.
    
    **Constraints**: This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
  listener.insert_headers.X-Forwarded-Tls-Ja4-alias
    string    **Definition**: Specifies the name of the X-Forwarded-Tls-Ja4 header.
    
    **Constraints**: This parameter takes effect only if **X-Forwarded-Tls-Ja4-enable** is set to **true**. This parameter is available only for HTTPS, TERMINATED_HTTPS, and QUIC listeners.
    
    **Range**: 1 to 40 characters. Only letters, hyphens (-), underscores (_), and digits are allowed.
    
    **Default value**: N/A
  listener.loadbalancers.[N].id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  listener.name
    string    **Definition**: Specifies the name of the listener. If you leave the listener name empty, you cannot locate it in the listener list and view its details.
    
    **Range**: N/A
  listener.project_id
    string    **Definition**: Specifies the ID of the project that the listener belongs to.
    
    **Range**: N/A
  listener.enterprise_project_id
    string    **Definition**: Specifies the enterprise project ID.
    
    **Range**: N/A
  listener.protocol
    string    **Definition**: Specifies the protocol of the listener.
    
    [**Range**: TCP, UDP, HTTP, HTTPS, TERMINATED_HTTPS, QUIC, IP, or TLS. IP is only available for listeners that will be added to gateway load balancers.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    [**Range**: The value can be **TCP**, **UDP**, **HTTP**, or **HTTPS**.](tag:hcso_dt)
    [**Range**: The value can be **TCP**, **UDP**, **HTTP**, **HTTPS**, or **IP**. **IP** is only available for listeners that will be added to gateway load balancers.](tag:hws_eu)
  listener.protocol_port
    integer    **Definition**: Specifies the port used by the listener.
    
    **Default value**: N/A
  listener.sni_container_refs.[N]
    array<string>    **Definition**: Specifies the IDs of SNI certificates (server certificates with domain names) used by the listener. 
    
    **Range**: N/A
  listener.sni_match_algo
    string    **Definition**: Specifies how wildcard domain name matches with the SNI certificates used by the listener.
    
    **Range**: **longest_suffix** indicates longest suffix match. **wildcard** indicates wildcard match.
  listener.tags.[N].key
    string    **Definition**: Specifies the tag key.
    
    **Range**: N/A
  listener.tags.[N].value
    string    **Definition**: Specifies the tag value.
    
    **Range**: N/A
  listener.updated_at
    string    **Definition**: Specifies the time when the listener was updated.
    
    **Range**: The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*, for example, 2021-07-30T12:03:44Z.
  listener.tls_ciphers_policy
    string    **Definition**: Specifies the security policy used by the listener.
    
    [**Range**: tls-1-0-inherit, tls-1-0, tls-1-1, tls-1-2, tls-1-2-strict, tls-1-2-fs, tls-1-0-with-1-3, tls-1-2-fs-with-1-3, hybrid-policy-1-0, or tls-1-2-strict-no-cbc. The default value is tls-1-2.](tag:hws,hws_hk,ocb,tlf,ctc,hcso,ct,sbc,tm,cmcc,dt)
    
    [**Range**: tls-1-0, tls-1-1, tls-1-2, or tls-1-2-strict. The default value is tls-1-2.](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [TLS 1.3 is not supported.](tag:tm,hws_eu,g42,hk_g42)
  listener.security_policy_id
    string    **Definition**: Specifies the ID of the custom security policy. 
    
    **Range**: N/A
  listener.enable_member_retry
    boolean    **Definition**: Specifies whether to enable health check retries for backend servers.
    
    **Range**: **true** indicates health check retries will be enabled. **false** indicates health check retries will be disabled.
  listener.keepalive_timeout
    integer    **Definition**: Specifies the idle timeout duration, in seconds. If the load balancer receives no requests within the idle timeout duration, it will disconnect the connection with the client and establish a new connection when there is a new request.
    
    **Range**:
    - For TCP and IP listeners, the value ranges from 10s to 4000s. The default value is 300s.
    - For HTTP, HTTPS, and TERMINATED_HTTPS listeners, the value ranges from 0s to 4000s. The default value is 60s.
  listener.client_timeout
    integer    **Definition**: Specifies the timeout duration for waiting for a response from a client, in seconds. There are two situations:
    - If the client fails to send a request header to the load balancer within the timeout duration, the request will be interrupted.
    - If the interval between two consecutive request bodies reaching the load balancer is greater than the timeout duration, the connection will be disconnected.
    
    **Range**: 1-300
  listener.member_timeout
    integer    **Definition**: Specifies the timeout duration for waiting for a response from a backend server, in seconds. If the backend server fails to respond after the timeout duration elapses, the load balancer will stop waiting and return HTTP 504 Gateway Timeout to the client.
    
    **Range**: 1-300
  listener.ipgroup.ipgroup_id
    string    **Definition**: Specifies the ID of the IP address group associated with the listener.
    This parameter is mandatory during creation and is optional during update.
    
    **Constraints**:
    The specified IP address group must exist, and the value cannot be **null**. Otherwise, the IP address group conflicts with **enable_ipgroup**.
  listener.ipgroup.enable_ipgroup
    boolean    **Definition**: Specifies whether access control is enabled.
    A listener with access control enabled can be directly deleted.
    
    **Range**:
    - **true**: Access control is enabled.
    - **false**: Access control is disabled.
  listener.ipgroup.type
    string    **Definition**: Specifies how access to the listener is controlled.
    
    **Range**:
    - **white**: A whitelist will be configured. Only IP addresses in the whitelist can access the listener.
    - **black**: A blacklist will be configured. IP addresses in the blacklist are not allowed to access the listener.
  listener.transparent_client_ip_enable
    boolean    **Definition**: Specifies whether to pass source IP addresses of the clients to backend servers. If it is enabled, the source IP addresses of the clients will be passed to the backend server.
    [This parameter applies only to TCP/UDP listeners added to a shared load balancer.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    
    **Range**:
    - TCP or UDP listeners of shared load balancers: The value can be **true** or **false**, and the default value is **false** if this parameter is not passed.
    - HTTP or HTTPS listeners of shared load balancers: The value can only be **true**, and the default value is **true** if this parameter is not passed.
    - All listeners of dedicated load balancers: The value can only be **true**, and the default value is **true** if this parameter is not passed.
  listener.proxy_protocol_enable
    boolean    **Definition**: Specifies whether to enable ProxyProtocol to pass the source IP addresses of the clients to backend servers. This parameter is available only for TLS listeners and does not take effect for other types of listeners.
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  listener.enhance_l7policy_enable
    boolean    **Definition**: Specifies whether to enable advanced forwarding. If advanced forwarding is enabled, more flexible forwarding policies and rules are supported. 
    
    The following scenarios are supported:
    - **action** can be set to **REDIRECT_TO_URL** (requests will be redirected to another URL) or **FIXED_RESPONSE** (a fixed response body will be returned to clients).
    - Parameters **priority**, **redirect_url_config**, and **fixed_response_config** can be specified in a forwarding policy.
    - **type** can be set to **METHOD**, **HEADER**, **QUERY_STRING**, or **SOURCE_IP** for a forwarding rule.
    - If **type** is set to **HOST_NAME** for a forwarding rule, the value of the forwarding rule supports wildcard asterisks (*).
    - Parameter **conditions** can be specified for forwarding rules.
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  listener.quic_config.quic_listener_id
    string    **Definition**: Specifies the ID of the QUIC listener.
    
    **Range**: N/A
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listener.quic_config.enable_quic_upgrade
    boolean    **Definition**: Specifies whether to enable QUIC upgrade. If this option is enabled, HTTPS listeners will be upgraded to QUIC listeners.
    
    **Range**:
    - **True**: Enable QUIC upgrade.
    - **False**: Disable QUIC upgrade.
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt,dt)
  listener.protection_status
    string    **Definition**: Specifies the protection status.
    
    **Range**:
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
  listener.protection_reason
    string    **Definition**: Specifies why modification protection is enabled. 
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
  listener.gzip_enable
    boolean    **Definition**: Specifies whether to enable **gzip_enable** for a load balancer. 
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
  listener.port_ranges.[N].start_port
    integer    **Definition**: Specifies the start port number.
    
    **Constraints**: N/A
    
    **Range**: 1-65535
    
    **Default value**: N/A
  listener.port_ranges.[N].end_port
    integer    **Definition**: Specifies the end port number. 
    
    **Constraints**: The value must be greater than or equal to the start port number.
    
    **Range**: 1-65535
    
    **Default value**: N/A
  listener.ssl_early_data_enable
    boolean    **Definition**: Specifies whether to enable zero round trip time resumption (0-RTT) for listeners.
    
    **Constraints**: This option can be configured only for HTTPS listeners and depends on the TLS 1.3 security policy protocols.
  listener.cps
    integer    **Definition**: Specifies the maximum number of new connections that a listener can handle per second. If the value is greater than the number defined in the load balancer flavors, the latter is used as the limit.
    
    **Range**: 0 to 1000000
  listener.connection
    integer    **Definition**: Specifies the maximum number of concurrent connections that a listener can handle per second. If the value is greater than the number defined in the load balancer flavors, the latter is used as the limit.
    
    **Range**: 0 to 1000000
  listener.nat64_enable
    boolean    **Definition**: Specifies whether to translate between IPv4 and IPv6 addresses. This option allows a client to access IPv4 or IPv6 backend servers by accessing the IPv4 or IPv6 address of a load balancer.
    
    **Range**:
    **true**: Enable **nat64_enable**.
    **false**: Disable **nat64_enable**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "listener": {
    "admin_state_up": true,
    "client_ca_tls_container_ref": null,
    "client_timeout": null,
    "connection_limit": -1,
    "created_at": "2019-04-02T00:12:32Z",
    "default_pool_id": null,
    "default_tls_container_ref": null,
    "description": null,
    "enable_member_retry": true,
    "http2_enable": false,
    "id": "0b11747a-b139-492f-9692-2df0b1c87193",
    "insert_headers": {
      "X-Forwarded-ELB-IP": true
    },
    "ipgroup": null,
    "keepalive_timeout": null,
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
    "sni_container_refs": [],
    "tags": [],
    "tls_ciphers_policy": "tls-1-2",
    "transparent_client_ip_enable": false,
    "updated_at": "2019-04-02T00:12:32Z"
  },
  "request_id": "f4c4aca8-df16-42e8-8836-33e4b8e9aa8e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
