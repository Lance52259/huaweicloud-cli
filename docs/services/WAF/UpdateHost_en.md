# UpdateHost

This API is used to update configurations of domain names protected with cloud WAF. The new origin server information will overwrite the old origin server information. If you want to keep the old information, provide them as new data. You can provide only the updated information in the request body.

- Service: WAF (WAF)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/waf/instance/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Domain name ID. You can call the **ListHost** API to obtain the domain name ID.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - **A specific enterprise project ID**: Enter a maximum of 36 characters.
    
    **Default Value**
    0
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
  --exclusive_ip
    optional    boolean    body    Whether a dedicated IP address is used.
     - **true**: A dedicated IP address is used.
     - **false**: No dedicated IP addresses are used.
  --extend.{*}
    optional    string    body    Extended field, which is used to store some configuration information of the protected domain name.
  --flag.cname
    optional    string    body    **old**: The old CNAME record is used. **new**: The new CNAME record is used.
  --flag.ipv6
    optional    string    body    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  --flag.is_dual_az
    optional    string    body    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  --flag.pci_3ds
    optional    string    body    Whether to enable PCI 3DS compliance check.
     - **true**: enabled
     - **false**: disabled
  --flag.pci_dss
    optional    string    body    Whether to enable PCI DSS compliance check.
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
     -$origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
  --http2_enable
    optional    boolean    body    Whether HTTP/2 is supported.
    - **true**: HTTP/2 is supported.
    - **false**: HTTP/2 is not supported.
  --ipv6_enable
    optional    boolean    body    Whether to enable IPv6 protection. Only the professional and enterprise editions support IPv6 protection.
     - **true**: IPv6 protection is enabled.
     - **false**: IPv6 protection is disabled.
  --paid_type
    optional    string    body    **Definition**
    Package payment mode. The value of this parameter specifies the billing mode of the package.
    **Constraints**
    N/A
    **Range**
     - **prePaid**: yearly/monthly billing
     - **postPaid**: pay-per-use billing
    
    **Default Value**
    prePaid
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
    optional    string    body    Type of the origin server address: IPv4 or IPv6.
  --server.[N].weight
    optional    integer    body    Weight of the origin server. The load balancing algorithm allocates requests to the origin server based on the weight. The default value is **1**. This parameter is not required for cloud mode.
  --timeout_config.connect_timeout
    optional    integer    body    Timeout for WAF to connect to the origin server.
  --timeout_config.read_timeout
    optional    integer    body    Timeout for WAF to receive responses from the origin server.
  --timeout_config.send_timeout
    optional    integer    body    Timeout for WAF to send requests to the origin server.
  --tls
    optional    string    body    Minimum TLS version (TLS v1.0, TLS v1.1, or TLS v1.2). The default value is TLS v1.0. Requests that do not meet the minimum TLS version cannot access the website.
  --traffic_mark.cookie
    optional    string    body    Session tag, which is used for the cookie-based known attack rules. This tag must be configured for cookie-based known attack rules.
  --traffic_mark.params
    optional    string    body    User tag. This tag is used to block possibly malicious requests based on the Params attribute of an attack source. This tag must be configured for Params-based known attack rules.
  --traffic_mark.sip.[N]
    optional    array<string>    body    IP tag: The HTTP request header field of the original client IP address.
  --web_tag
    optional    string    body    Website name, which is the website name displayed on the domain name details page on the WAF console.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
    "exclusive_ip": true,
    "extend": {
      "{*}": "value"
    },
    "flag": {
      "cname": "old",
      "ipv6": "true",
      "is_dual_az": "true",
      "pci_3ds": "true",
      "pci_dss": "true"
    },
    "forward_header_map": {
      "{*}": "value"
    },
    "http2_enable": true,
    "ipv6_enable": true,
    "paid_type": "prePaid",
    "proxy": true,
    "server": [
      {
        "address": "string",
        "back_protocol": "HTTP",
        "front_protocol": "HTTP",
        "port": 0,
        "type": "ipv4",
        "weight": 0
      }
    ],
    "timeout_config": {
      "connect_timeout": 0,
      "read_timeout": 0,
      "send_timeout": 0
    },
    "tls": "TLS v1.0",
    "traffic_mark": {
      "cookie": "string",
      "params": "string",
      "sip": [
        {}
      ]
    },
    "web_tag": "string"
  },
  "path": {
    "instance_id": "value",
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
hcloud WAF UpdateHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Domain name ID.
  hostname
    string    Domain name added to cloud WAF.
  policyid
    string    ID of the protection policy used for the domain name.
  domainid
    string    Account ID. You can obtain it from **My Credentials** > **Account ID** page on the Huawei Cloud management console.
  projectid
    string    Project ID. To obtain it, log in to the Huawei Cloud console, click the username, choose **My Credentials**, and find the project ID in the **Projects** list.
  enterprise_project_id
    string    Enterprise project ID. To obtain it, log in to the Huawei Cloud management console, click the username, choose **Enterprise** > **Project Management**, click the project name, and locate the project ID.
  protocol
    string    Backend protocol type. The value can be HTTPS, HTTP, or HTTP&HTTPS.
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
    string    Type of the origin server address: IPv4 or IPv6.
  proxy
    boolean    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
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
  access_code
    string    CNAME prefix. A complete CNAME domain name consists of the access code and CNAME suffix.
  locked
    integer    This parameter is reserved for freezing and unlocking domain names. Currently, this parameter is not supported.
  timestamp
    integer    Timestamp when the protected domain name was created (Unit: ms)
  certificateid
    string    HTTPS certificate ID.
  certificatename
    string    Certificate name.
  tls
    string    Minimum TLS version (TLS v1.0, TLS v1.1, or TLS v1.2). The default value is TLS v1.0. Requests that do not meet the minimum TLS version cannot access the website.
  cipher
    string    Cipher suite. Options: **cipher_1**, **cipher_2**, **cipher_3**, **cipher_4**, **cipher_default**.
     - **cipher_1**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!DES:!MD5:!PSK:!RC4:!kRSA:!SRP:!3DES:!DSS:!EXP:!CAMELLIA:@STRENGTH
     - **cipher_2**: The cryptographic algorithm is EECDH+AESGCM:EDH+AESGCM
    - **cipher_3**: The cryptographic algorithm is ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-SHA384:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH
     - **cipher_4**: The cryptographic algorithm is ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!EDH
     - **cipher_5**: The cryptographic algorithm is AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH
     - **cipher_6**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256
     - **cipher_default**: The cryptographic algorithm is ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH:!AESGCM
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
  extend.{*}
    string    Extended field, which is used to store some configuration information of the protected domain name.
  web_tag
    string    Website name, which is the same as the website name in the domain name details on the WAF console.
  traffic_mark.sip.[N]
    array<string>    IP tag: The HTTP request header field of the original client IP address.
  traffic_mark.cookie
    string    Session tag, which is used for the cookie-based known attack rules. This tag must be configured for cookie-based known attack rules.
  traffic_mark.params
    string    User tag. This tag is used to block possibly malicious requests based on the Params attribute of an attack source. This tag must be configured for Params-based known attack rules.
  circuit_breaker.switch
    boolean    Breakdown protection switch that controls whether to enable connection protection.
     - **true**: Connection protection is enabled.
     - **false**: Connection protection is disabled.
  circuit_breaker.dead_num
    integer    502/504 error quantity threshold. The threshold is based on the total 502/504 errors occurred every 30s.
  circuit_breaker.dead_ratio
    number    Percentage of 502/504 errors (%). When the percentage of 502/504 errors in the total number of requests reaches the specified value and the time threshold, breakdown protection is triggered.
  circuit_breaker.block_time
    integer    Protection period upon the first breakdown. During this period, WAF stops forwarding client requests.
  circuit_breaker.superposition_num
    integer    The maximum multiplier you can use for consecutive breakdowns. The number of breakdowns is counted from 0 every time the accumulated breakdown protection duration reaches 3,600s. For example, the initial protection time is set to 180s, and the multiplier is set to 3.
     - If the number of triggering times is 2 (that is, less than 3), the protection period is 360s.
    - If the number of triggering times is 3 or the above, the protection period is 540s.
    - If the duration of all protection periods exceeds 1 hour (3,600s), the protection period is counted from zero.
  circuit_breaker.suspend_num
    integer    Threshold of the number of read waiting URL requests. When the number of read waiting URL requests reaches the threshold, connection protection is triggered.
  circuit_breaker.sus_block_time
    integer    Breakdown protection duration when the number of read waiting URL requests exceeds the threshold. When the number of read waiting URL requests reaches the protection time triggered by the threshold, WAF stops forwarding user requests.
  lb_algorithm
    string    **Definition**
    Load balancing (available only for professional and enterprise editions).
    **Constraints**
    N/A
    **Range**
     - **ip_hash**: Requests from the same IP address are routed to the same backend server.
     - **round_robin**: weighted round robin load balancing. Requests are distributed across backend servers in turn based on the weight you assign to each server.
     - **session hash**: Requests with the same session tag are routed to the same origin server. To enable this algorithm, configure traffic identifiers for known attack sources, or session hash algorithm cannot take effect.
    
    **Default Value**
    N/A
  timeout_config.connect_timeout
    integer    Timeout for WAF to connect to the origin server.
  timeout_config.send_timeout
    integer    Timeout for WAF to send requests to the origin server.
  timeout_config.read_timeout
    integer    Timeout for WAF to receive responses from the origin server.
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
  description
    string    Website remarks.
  http2_enable
    boolean    Whether HTTP/2 is supported.
    - **true**: HTTP/2 is supported.
    - **false**: HTTP/2 is not supported.
  exclusive_ip
    boolean    Whether a dedicated IP address is used.
     - **true**: A dedicated IP address is used.
     - **false**: No dedicated IP addresses are used.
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
     -$origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_code": "4f5372610cdc44f7970759fcca138c81",
  "access_status": 0,
  "block_page": {
    "template": "default"
  },
  "description": "",
  "domainid": "d4ecb00b031941ce9171b7bc3386883f",
  "enterprise_project_id": "0",
  "exclusive_ip": false,
  "flag": {
    "cname": "new",
    "ipv6": "false",
    "is_dual_az": "true",
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostname": "www.demo.com",
  "http2_enable": false,
  "id": "e91ad96e379b4bea84f8fcda3d153370",
  "locked": 0,
  "policyid": "f385eceedf7c4c34a4d1def19eafbe85",
  "projectid": "0456cf04d6f64725ab02ed5bd2efdfa4",
  "protect_status": 1,
  "protocol": "HTTP",
  "proxy": false,
  "server": [
    {
      "address": "x.x.x.x",
      "back_protocol": "HTTP",
      "front_protocol": "HTTP",
      "port": 80,
      "type": "ipv4",
      "weight": 1
    },
    {
      "address": "1.1.1.4",
      "back_protocol": "HTTP",
      "front_protocol": "HTTP",
      "port": 80,
      "type": "ipv4",
      "weight": 1
    }
  ],
  "timestamp": 1650423573577,
  "web_tag": "we"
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
