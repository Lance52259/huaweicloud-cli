# CreateHost

This API is used to add a domain name to the cloud WAF.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/instance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --hostname
    required    string    body    Domain name. Enter a maximum of 64 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed, for example, www.domain.com.
  --proxy
    required    boolean    body    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
  --server.[N].address
    required    string    body    IP address of origin server accessed by the client.
  --server.[N].back_protocol
    required    string    body    **Definition**
    Protocol used by WAF to forward client requests to the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    
    **Default Value**
    N/A
  --server.[N].front_protocol
    required    string    body    **Definition**
    Protocol used by the client to access the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    
    **Default Value**
    N/A
  --server.[N].port
    required    integer    body    Port used by WAF to forward client requests to the origin server.
  --server.[N].type
    required    string    body    Type of the origin server address: IPv4 or IPv6.
  --certificateid
    optional    string    body    HTTPS certificate ID. You can call the **ListCertificates** API to obtain it.
     - This parameter is not required if the client protocol is HTTP.
     - This parameter is mandatory if the client protocol is HTTPS.
  --certificatename
    optional    string    body    Certificate name.
     - This parameter is not required if the client protocol is HTTP.
     - This parameter is mandatory if the client protocol is HTTPS.
  --description
    optional    string    body    Domain name description.
  --exclusive_ip
    optional    boolean    body    Whether a dedicated IP address is used.
     - **true**: A dedicated IP address is used.
     - **false**: No dedicated IP addresses are used.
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
  --lb_algorithm
    optional    string    body    **Definition**
    Load balancing (available only for professional and enterprise editions).
    **Constraints**
    N/A
    **Range**
     - **ip_hash**: Requests from the same IP address are routed to the same backend server.
     - **round_robin**: weighted round robin load balancing. Requests are distributed across backend servers in turn based on the weight you assign to each server.
     - **session hash**: Requests with the same session tag are routed to the same origin server. To enable this algorithm, configure traffic identifiers for known attack sources, or session hash algorithm cannot take effect.
    
    **Default Value**
    N/A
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
  --policyid
    optional    string    body    ID of the policy initially used for the domain name. You can call the **ListPolicy** API to obtain it.
  --server.[N].weight
    optional    integer    body    Weight of the origin server. The load balancing algorithm allocates requests to the origin server based on the weight. The default value is **1**. This parameter is not required for cloud mode.
  --web_tag
    optional    string    body    Website name, which is the website name displayed on the domain name details page on the WAF console.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreateHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreateHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certificateid": "string",
    "certificatename": "string",
    "description": "string",
    "exclusive_ip": true,
    "forward_header_map": {
      "{*}": "value"
    },
    "hostname": "string",
    "lb_algorithm": "ip_hash",
    "paid_type": "prePaid",
    "policyid": "string",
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
    "web_tag": "string"
  },
  "path": {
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
hcloud WAF CreateHost --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Policy ID.
  access_code
    string    CNAME prefix. A complete CNAME domain name consists of the access code and CNAME suffix.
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
  protocol
    string    Returned client protocol type.
  certificateid
    string    Returned certificate ID.
  certificatename
    string    Certificate name.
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
  timestamp
    integer    Time the domain name is added to WAF.
  exclusive_ip
    boolean    Whether a dedicated IP address is used.
     - **true**: A dedicated IP address is used.
     - **false**: No dedicated IP addresses are used.
  web_tag
    string    Website name, which is the website name displayed on the domain name details page on the WAF console.
  http2_enable
    boolean    Whether HTTP/2 is supported.
    - **true**: HTTP/2 is supported.
    - **false**: HTTP/2 is not supported.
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
  extend.{*}
    string    Extended field, which is used to store some configuration information of the protected domain name.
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
  "access_code": "1b18879b9d064f8bbcbf8abce7294cac",
  "access_status": 0,
  "block_page": {
    "template": "default"
  },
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
  "id": "31af669f567246c289771694f2112289",
  "policyid": "41cba8aee2e94bcdbf57460874205494",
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
    }
  ],
  "timestamp": 1650527546420,
  "web_tag": ""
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
