# UpdatePremiumHost

This API is used to update configurations of domain names protected with a dedicated WAF instance. The new origin server information will overwrite the old origin server information. If you want to keep the old information, provide them as new data. You can provide only the updated information in the request body.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/premium-waf/host/{{host_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Domain name ID, which is obtained by calling the API (ListPremiumHost) for obtaining domain name list in dedicated mode.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --access_status
    optional    integer    body    **Definition**
    Domain name access status.
    **Constraints**
    N/A
    **Range**
    - **0**: Inaccessible
    - **1**: Accessible
    **Default Value**
    N/A
  --block_page.custom_page.content
    optional    string    body    Configure the page content based on the selected page type. For details, see the *Web Application Firewall User Guide*.
  --block_page.custom_page.content_type
    optional    string    body    **Definition**
    Content type of the custom alarm page.
    **Constraints**
    N/A
    **Range**
     - text/html
     - text/xml
     - application/json
    **Default Value**
    N/A
  --block_page.custom_page.status_code
    optional    string    body    Response status code.
  --block_page.redirect_url
    optional    string    body    URL of the redirection page.
  --block_page.template
    optional    string    body    Template name. **default**: the default page. **custom**: the custom alarm page. **redirect**: redirection.
  --certificateid
    optional    string    body    HTTPS certificate ID. You can call the **ListCertificates** API to obtain it.
     - This parameter is not required if the client protocol is HTTP.
     - This parameter is mandatory if the client protocol is HTTPS.
  --certificatename
    optional    string    body    Certificate name.
     - This parameter is not required if the client protocol is HTTP.
     - This parameter is mandatory if the client protocol is HTTPS.
  --cipher
    optional    string    body    Cipher suite. Options: **cipher_1**, **cipher_2**, **cipher_3**, **cipher_4**, **cipher_default**.
     - **cipher_1**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!DES:!MD5:!PSK:!RC4:!kRSA:!SRP:!3DES:!DSS:!EXP:!CAMELLIA:@STRENGTH
     - **cipher_2**: The cryptographic algorithm is EECDH+AESGCM:EDH+AESGCM
    - **cipher_3**: The cryptographic algorithm is ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-SHA384:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH
     - **cipher_4**: The cryptographic algorithm is ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!EDH
     - **cipher_5**: The cryptographic algorithm is AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH
     - **cipher_6**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256
     - **cipher_default**: The cryptographic algorithm is ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH:!AESGCM
  --circuit_breaker.block_time
    optional    integer    body    Protection period upon the first breakdown. During this period, WAF stops forwarding client requests.
  --circuit_breaker.dead_num
    optional    integer    body    502/504 error quantity threshold. The threshold is based on the total 502/504 errors occurred every 30s.
  --circuit_breaker.dead_ratio
    optional    number    body    Percentage of 502/504 errors (%). When the percentage of 502/504 errors in the total number of requests reaches the specified value and the time threshold, breakdown protection is triggered.
  --circuit_breaker.superposition_num
    optional    integer    body    The maximum multiplier you can use for consecutive breakdowns. The number of breakdowns is counted from 0 every time the accumulated breakdown protection duration reaches 3,600s. For example, the initial protection time is set to 180s, and the multiplier is set to 3.
     - If the number of triggering times is 2 (that is, less than 3), the protection period is 360s.
    - If the number of triggering times is 3 or the above, the protection period is 540s.
    - If the duration of all protection periods exceeds 1 hour (3,600s), the protection period is counted from zero.
  --circuit_breaker.sus_block_time
    optional    integer    body    Breakdown protection duration when the number of read waiting URL requests exceeds the threshold. When the number of read waiting URL requests reaches the protection time triggered by the threshold, WAF stops forwarding user requests.
  --circuit_breaker.suspend_num
    optional    integer    body    Threshold of the number of read waiting URL requests. When the number of read waiting URL requests reaches the threshold, connection protection is triggered.
  --circuit_breaker.switch
    optional    boolean    body    Breakdown protection switch that controls whether to enable connection protection.
     - **true**: Connection protection is enabled.
     - **false**: Connection protection is disabled.
  --flag.pci_3ds
    optional    string    body    Status of the PCI 3DS compliance check. This parameter must be used together with **tls** and **cipher**. **tls** must be set to **TLS v1.2**, and **cipher** must be set to **cipher_2**. Note: PCI 3DS compliance check cannot be disabled after being enabled. Before enabling PCI 3DS compliance check, read the description of PCI 3DS compliance check in WAF documentation in Help Center.
     - **true**: enabled
     - **false**: disabled
  --flag.pci_dss
    optional    string    body    Status of the PCI DSS compliance check. This parameter must be used together with **tls** and **cipher**. **tls** must be set to **TLS v1.2**, and **cipher** must be set to **cipher_2**. Note: Before enabling the check, read the corresponding description in WAF documentation in Help Center.
     - **true**: enabled
     - **false**: disabled
  --forward_header_map.{*}
    optional    string    body    Field forwarding configuration. WAF inserts the added fields into the header and forwards the header to the origin server. The key cannot be the same as the native Nginx field. The options of **Value** are as follows:
     - $time_local 
     - $request_id 
     - $connection_requests 
     - $tenant_id 
     - $project_id 
     - $remote_addr 
     - $remote_port 
     - $scheme 
     - $request_method 
     - $http_host 
     - $origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
  --locked
    optional    integer    body    This parameter is reserved for freezing and unlocking domain names. Currently, this parameter is not supported.
  --mode
    optional    string    body    Special domain name mode in dedicated mode. This parameter is required only for special WAF modes, such as ELB.
  --pool_ids.[N]
    optional    array<string>    body    Dedicated engine group to which the domain name in special mode belongs (this parameter is required only in special mode, for example, ELB access).
  --protect_status
    optional    integer    body    **Definition**
    Domain name protection status.
    **Constraints**
    N/A
    **Range**
     - **-1**: WAF protection is bypassed. Requests are directly sent to backend servers without passing through WAF.
     - **0**: WAF protection is suspended. WAF only forwards requests for the domain name but does not detect attacks.
     - **1**: WAF protection is enabled. WAF detects attacks based on the configured policy.
    **Default Value**
    N/A
  --proxy
    optional    boolean    body    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
  --server.[N].address
    optional    string    body    IP address of origin server accessed by the client.
  --server.[N].back_protocol
    optional    string    body    **Definition**
    Protocol used by WAF to forward client requests to the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    **Default Value**
    N/A
  --server.[N].front_protocol
    optional    string    body    **Definition**
    Protocol used by the client to access the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    **Default Value**
    N/A
  --server.[N].port
    optional    integer    body    Port used by WAF to forward client requests to the origin server.
  --server.[N].type
    optional    string    body    Type of the origin server address: IPv4 or IPv6
  --server.[N].vpc_id
    optional    string    body    VPC ID. You can query the VPC ID in the following way:
     - **1**. Query the name of the VPC where the dedicated engine (instance) is provisioned. To do so, log in to the WAF console and choose **Instance Management** > **Dedicated Engine**, locate the target instance, and check the **VPC** and **Subnet** column. The VPC name is displayed in the VPC and subnet columns.
     - **2**. Go to the VPC console and choose **Virtual Private Cloud** > **My VPCs**. You can copy the ID next to the VPC name or click the VPC name and copy the ID in the **VPC Information** area.
  --server.[N].weight
    optional    integer    body    Weight of the origin server. The load balancing algorithm allocates requests to the origin server based on the weight. The default value is **1**. This parameter is not required for cloud mode.
  --timeout_config.connect_timeout
    optional    integer    body    Timeout for WAF to connect to the origin server.
  --timeout_config.read_timeout
    optional    integer    body    Timeout for WAF to receive responses from the origin server.
  --timeout_config.send_timeout
    optional    integer    body    Timeout for WAF to send requests to the origin server.
  --timestamp
    optional    integer    body    Timestamp.
  --tls
    optional    string    body    Minimum TLS version (TLS v1.0, TLS v1.1, or TLS v1.2). The default value is TLS v1.0. Requests that do not meet the minimum TLS version cannot access the website.
  --traffic_mark.cookie
    optional    string    body    Session tag, which is used for the cookie-based known attack rules. This tag must be configured for cookie-based known attack rules.
  --traffic_mark.params
    optional    string    body    User tag. This tag is used to block possibly malicious requests based on the Params attribute of an attack source. This tag must be configured for Params-based known attack rules.
  --traffic_mark.sip.[N]
    optional    array<string>    body    IP tag: The HTTP request header field of the original client IP address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdatePremiumHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdatePremiumHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_status": 0,
    "block_page": {
      "custom_page": {
        "content": "string",
        "content_type": "text/html",
        "status_code": "string"
      },
      "redirect_url": "string",
      "template": "string"
    },
    "certificateid": "string",
    "certificatename": "string",
    "cipher": "cipher_1",
    "circuit_breaker": {
      "block_time": 0,
      "dead_num": 0,
      "dead_ratio": 0,
      "superposition_num": 0,
      "sus_block_time": 0,
      "suspend_num": 0,
      "switch": true
    },
    "flag": {
      "pci_3ds": "true",
      "pci_dss": "true"
    },
    "forward_header_map": {
      "{*}": "value"
    },
    "locked": 0,
    "mode": "string",
    "pool_ids": [
      {}
    ],
    "protect_status": -1,
    "proxy": true,
    "server": [
      {
        "address": "string",
        "back_protocol": "HTTP",
        "front_protocol": "HTTP",
        "port": 0,
        "type": "ipv4",
        "vpc_id": "string",
        "weight": 0
      }
    ],
    "timeout_config": {
      "connect_timeout": 0,
      "read_timeout": 0,
      "send_timeout": 0
    },
    "timestamp": 0,
    "tls": "TLS v1.0",
    "traffic_mark": {
      "cookie": "string",
      "params": "string",
      "sip": [
        {}
      ]
    }
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdatePremiumHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Domain name ID
  hostname
    string    Domain name added to the dedicated WAF instance
  protocol
    string    Client protocol, which is the protocol used by a client (for example, a browser) to access your website.
  server.[N].front_protocol
    string    **Definition**
    Protocol used by the client to access the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    **Default Value**
    N/A
  server.[N].back_protocol
    string    **Definition**
    Protocol used by WAF to forward client requests to the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    **Default Value**
    N/A
  server.[N].weight
    integer    Weight of the origin server. The load balancing algorithm allocates requests to the origin server based on the weight. The default value is **1**. This parameter is not required for cloud mode.
  server.[N].address
    string    IP address of origin server accessed by the client.
  server.[N].port
    integer    Port used by WAF to forward client requests to the origin server.
  server.[N].type
    string    Type of the origin server address: IPv4 or IPv6
  server.[N].vpc_id
    string    VPC ID. You can query the VPC ID in the following way:
     - **1**. Query the name of the VPC where the dedicated engine (instance) is provisioned. To do so, log in to the WAF console and choose **Instance Management** > **Dedicated Engine**, locate the target instance, and check the **VPC** and **Subnet** column. The VPC name is displayed in the VPC and subnet columns.
     - **2**. Go to the VPC console and choose **Virtual Private Cloud** > **My VPCs**. You can copy the ID next to the VPC name or click the VPC name and copy the ID in the **VPC Information** area.
  proxy
    boolean    Whether a proxy is used for the protected domain name.
    - **false**: No proxies are used.
    - **true**: A proxy is used.
  locked
    integer    This parameter is reserved, which will be used to freeze a domain name.
  timestamp
    integer    Time the domain name was added to WAF.
  tls
    string    Minimum TLS version. The value can be **TLS v1.0**, **TLS v1.1**, or **TLS v1.2**. TLS v1.0 is used by default.
  cipher
    string    Cipher suite. Options: **cipher_1**, **cipher_2**, **cipher_3**, **cipher_4**, **cipher_default**.
     - **cipher_1**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!DES:!MD5:!PSK:!RC4:!kRSA:!SRP:!3DES:!DSS:!EXP:!CAMELLIA:@STRENGTH
     - **cipher_2**: The cryptographic algorithm is EECDH+AESGCM:EDH+AESGCM
    - **cipher_3**: The cryptographic algorithm is ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-SHA384:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH
     - **cipher_4**: The cryptographic algorithm is ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!EDH
     - **cipher_5**: The cryptographic algorithm is AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH
     - **cipher_6**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256
     - **cipher_default**: The cryptographic algorithm is ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH:!AESGCM
  extend.{*}
    string    Extended field, which is used to save some configuration information about the protected domain name.
  flag.pci_3ds
    string    Whether to enable PCI 3DS compliance check.
     - **true**: enabled
     - **false**: disabled
  flag.pci_dss
    string    Whether to enable PCI DSS compliance check.
     - **true**: enabled
     - **false**: disabled
  flag.cname
    string    **old**: The old CNAME record is used. **new**: The new CNAME record is used.
  flag.is_dual_az
    string    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  flag.ipv6
    string    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  mode
    string    **elb-shared** is returned if cloud load balancer access mode is used.
  loadbalancer_id
    string    ELB load balancer ID. This field is returned when the cloud load balancer access mode is used.
  listener_id
    string    ID of the listener configured for the ELB load balancer. This field is returned when the cloud load balancer access mode is used.
  protocol_port
    integer    Service port. This field is returned when the cloud load balancer access mode is used.
  description
    string    Domain name description
  policyid
    string    ID of the policy initially used for the domain name. You can call the **ListPolicy** API to query the policy list and view the ID of the specific policy.
  domainid
    string    Account ID. You can obtain it from **My Credentials** > **Account ID** page on the Huawei Cloud management console.
  projectid
    string    Project ID. To obtain it, log in to the Huawei Cloud console, click the username, choose **My Credentials**, and find the project ID in the **Projects** list.
  enterprise_project_id
    string    Enterprise project ID. To obtain it, log in to the Huawei Cloud management console, click the username, choose **Enterprise** > **Project Management**, click the project name, and locate the project ID.
  certificateid
    string    HTTPS certificate ID.
  certificatename
    string    Certificate name
  protect_status
    integer    **Definition**
    Domain name protection status.
    **Constraints**
    N/A
    **Range**
     - **-1**: WAF protection is bypassed. Requests are directly sent to backend servers without passing through WAF.
     - **0**: WAF protection is suspended. WAF only forwards requests for the domain name but does not detect attacks.
     - **1**: WAF protection is enabled. WAF detects attacks based on the configured policy.
    **Default Value**
    N/A
  access_status
    integer    **Definition**
    Domain name access status.
    **Constraints**
    N/A
    **Range**
    - **0**: Inaccessible
    - **1**: Accessible
    **Default Value**
    N/A
  web_tag
    string    Website name, which is the same as the website name in the domain name details on the WAF console.
  lb_algorithm
    string    Load balancing algorithm. Weighted round robin is used by default and cannot be changed.
  block_page.template
    string    Template name. **default**: the default page. **custom**: the custom alarm page. **redirect**: redirection.
  block_page.custom_page.status_code
    string    Response status code.
  block_page.custom_page.content_type
    string    **Definition**
    Content type of the custom alarm page.
    **Constraints**
    N/A
    **Range**
     - text/html
     - text/xml
     - application/json
    **Default Value**
    N/A
  block_page.custom_page.content
    string    Configure the page content based on the selected page type. For details, see the *Web Application Firewall User Guide*.
  block_page.redirect_url
    string    URL of the redirection page.
  traffic_mark.sip.[N]
    array<string>    IP tag: The HTTP request header field of the original client IP address.
  traffic_mark.cookie
    string    Session tag, which is used for the cookie-based known attack rules. This tag must be configured for cookie-based known attack rules.
  traffic_mark.params
    string    User tag. This tag is used to block possibly malicious requests based on the Params attribute of an attack source. This tag must be configured for Params-based known attack rules.
  timeout_config.connect_timeout
    integer    Timeout for WAF to connect to the origin server.
  timeout_config.send_timeout
    integer    Timeout for WAF to send requests to the origin server.
  timeout_config.read_timeout
    integer    Timeout for WAF to receive responses from the origin server.
  forward_header_map.{*}
    string    Field forwarding configuration. WAF inserts the added fields into the header and forwards the header to the origin server. The key cannot be the same as the native Nginx field. The options of **Value** are as follows:
     - $time_local 
     - $request_id 
     - $connection_requests 
     - $tenant_id 
     - $project_id 
     - $remote_addr 
     - $remote_port 
     - $scheme 
     - $request_method 
     - $http_host 
     - $origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
  access_progress.[N].step
    integer    Step.
     - **1**: Whitelist the WAF IP addresses.
     - **2**: Test connectivity.
     - **3**: Modify DNS resolution.
  access_progress.[N].status
    integer    **Definition**
    Completion status of the corresponding step.
    **Constraints**
    N/A
    **Range**
     - **0**: The step is not finished.
     - **1**: The step is finished.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_status": 0,
  "description": "",
  "domainid": "d4ecb00b031941ce9171b7bc3386883f",
  "enterprise_project_id": "0",
  "flag": {
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostname": "www.demo.com",
  "id": "27995fb98a2d4928a1e453e65ee8117a",
  "locked": 0,
  "policyid": "9555cda636ef4ca294dfe4b14bc94c47",
  "projectid": "05e33ecd328025dd2f7fc00696201fb4",
  "protect_status": 1,
  "protocol": "HTTP",
  "proxy": false,
  "server": [
    {
      "address": "192.168.0.209",
      "back_protocol": "HTTP",
      "front_protocol": "HTTP",
      "port": 80,
      "type": "ipv4",
      "vpc_id": "cf6dbace-b36a-4d51-ae04-52a8459ae247",
      "weight": 1
    }
  ],
  "timestamp": 1650590814885
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
