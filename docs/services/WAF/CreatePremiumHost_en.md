# CreatePremiumHost

This API is used to add a domain name to WAF using dedicated or cloud load balancer access mode.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/premium-waf/host`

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
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --hostname
    required    string    body    Protected domain name or IP address (port allowed).
  --proxy
    required    boolean    body    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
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
  --description
    optional    string    body    Domain name remarks.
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
  --listener_id
    optional    string    body    Listener ID. You can query the listener ID on the **Listeners** tab on the ELB console. If you leave this parameter blank, all listeners configured and to be configured for the load balancer will be protected by WAF. In cloud load balancer access mode, you are advised to set this parameter.
  --loadbalancer_id
    optional    string    body    ELB load balancer ID. This parameter is mandatory if you use the cloud load balancer access mode. You can query the ID on the ELB console.
  --mode
    optional    string    body    This parameter is mandatory if you use the cloud load balancer access mode. You need to set it **elb-shared**. Otherwise, leave this parameter blank.
  --policyid
    optional    string    body    ID of the protection policy initially used for the domain name. You can call the **ListPolicy** API to obtain it.
  --protocol_port
    optional    integer    body    Service port. This parameter is mandatory if you use the cloud load balancer access mode. The value ranges from 0 to 65,535.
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
  --web_tag
    optional    string    body    Website name, which is the website name displayed on the domain name details page on the WAF console.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreatePremiumHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreatePremiumHost --skeleton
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
    "description": "string",
    "forward_header_map": {
      "{*}": "value"
    },
    "hostname": "string",
    "listener_id": "string",
    "loadbalancer_id": "string",
    "mode": "string",
    "policyid": "string",
    "protocol_port": 0,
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
hcloud WAF CreatePremiumHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Domain name ID
  hostname
    string    Protected domain names
  protocol
    string    **Definition**
    Client protocol used by a client (for example, a browser) to access the website.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
     - **HTTP&HTTPS**: both
    **Default Value**
    N/A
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
    boolean    Whether to use a proxy
    - **true**: A proxy is used.
    - **false**: No proxies are used.
  locked
    integer    Domain name status. The value can be **0** or **1**.
    - **0**: The domain name is not frozen.
    - **1**: The domain name is frozen. This parameter is redundant in this version.
  timestamp
    integer    Time the domain name was added to WAF. The value is a 13-digit timestamp in ms.
  tls
    string    TLS version. You can use TLS v1.0, TLS v1.1, or TLS v1.2. TLS v1.0 is used by default. Parameter **tls** is available only when the client protocol is HTTPS.
  cipher
    string    The cipher parameter (**cipher_1**, **cipher_2**, **cipher_3**, **cipher_4**, **cipher_default**) is required only when the client protocol is HTTPS.
     - **cipher_1**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!DES:!MD5:!PSK:!RC4:!kRSA:!SRP:!3DES:!DSS:!EXP:!CAMELLIA:@STRENGTH
     - **cipher_2**: The cryptographic algorithm is EECDH+AESGCM:EDH+AESGCM
     - **cipher_3**: The cryptographic algorithm is ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-SHA384:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH
     - **cipher_4**: The cryptographic algorithm is ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!EDH
     - **cipher_5**: The cryptographic algorithm is AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH
     - **cipher_6**: The cryptographic algorithm is ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256
     - **cipher_default**: The cryptographic algorithm is ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH:!AESGCM
  extend.{*}
    string    Extended field, which is used to store some configuration information of the protected domain name.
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
    string    Domain name description.
  policyid
    string    ID of the protection policy initially used for the domain name. You can call the **ListPolicy** API to obtain it.
  domainid
    string    Account ID. You can obtain it from **My Credentials** > **Account ID** page on the Huawei Cloud management console.
  projectid
    string    Project ID. To obtain it, log in to the Huawei Cloud console, click the username, choose **My Credentials**, and find the project ID in the **Projects** list.
  enterprise_project_id
    string    Enterprise project ID. To obtain it, log in to the Huawei Cloud management console, click the username, choose **Enterprise** > **Project Management**, click the project name, and locate the project ID.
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
  "id": "51a5649e52d341a9bb802044950969dc",
  "locked": 0,
  "policyid": "1607df035bc847b582ce9c838c083b88",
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
      "vpc_id": "cf6dbace-b36a-4d51-ae04-52a3319ae247",
      "weight": 1
    }
  ],
  "timestamp": 1650596007113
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
