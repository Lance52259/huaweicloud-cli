# ShowPremiumHost

This API is used to query settings of domain names protected with dedicated WAF instances.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/premium-waf/host/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
```

## Examples

```bash
hcloud WAF ShowPremiumHost --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Domain name ID.
  hostname
    string    Domain name added to WAF in dedicated mode.
  protocol
    string    Client protocol used by a client (for example, a browser) to access the website.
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
    boolean    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
  locked
    integer    This parameter is reserved, which will be used to freeze a domain name.
  timestamp
    integer    Time the domain name was added to WAF.
  tls
    string    Minimum TLS version. You can use TLS v1.0, TLS v1.1, or TLS v1.2. TLS v1.0 is used by default. Parameter **tls** is required only when the client protocol is HTTPS.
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
  "certificateid": "360f992501a64de0a65c50a64d1ca7b3",
  "certificatename": "certificatename75315",
  "cipher": "cipher_1",
  "description": "",
  "domainid": "0ee78615ca08419f81f539d97c9ee353",
  "flag": {
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostname": "www.demo.com",
  "id": "ee896796e1a84f3f85865ae0853d8974",
  "locked": 0,
  "policyid": "df15d0eb84194950a8fdc615b6c012dc",
  "projectid": "550500b49078408682d0d4f7d923f3e1",
  "protect_status": 1,
  "protocol": "HTTPS",
  "proxy": false,
  "server": [
    {
      "address": "1.2.3.4",
      "back_protocol": "HTTPS",
      "front_protocol": "HTTPS",
      "port": 443,
      "type": "ipv4",
      "vpc_id": "ebfc553a-386d-4746-b0c2-18ff3f0e903d",
      "weight": 1
    }
  ],
  "timestamp": 1650593801380,
  "tls": "TLS v1.0"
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
