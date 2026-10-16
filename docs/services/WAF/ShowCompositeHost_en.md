# ShowCompositeHost

This API is used to query a protected domain name by ID.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/composite-waf/host/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    Domain name ID. In cloud mode, you can call the **ListHost** API to obtain it. In dedicated mode, you can call the **ListPremiumHost** API to obtain it.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
```

## Examples

```bash
hcloud WAF ShowCompositeHost --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Domain name ID.
  hostid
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
  proxy
    boolean    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
  timestamp
    integer    Time the domain name is added to WAF.
  paid_type
    string    **Definition**
    Package payment mode. The value of this parameter specifies the billing mode of the package.
    **Constraints**
    N/A
    **Range**
     - **prePaid**: yearly/monthly billing
     - **postPaid**: pay-per-use billing
    
    **Default Value**
    prePaid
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
  waf_type
    string    WAF mode used for the domain name. **cloud** indicates the cloud mode, and **premium** indicates the dedicated mode.
  web_tag
    string    Website name, which is the website name displayed on the domain name details page on the WAF console.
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
  premium_waf_instances.[N].id
    string    Engine instance ID.
  premium_waf_instances.[N].name
    string    Engine instance name.
  premium_waf_instances.[N].accessed
    boolean    Whether the engine instance has been connected. **false**: not connected; **true**: connected.
  description
    string    Domain name description.
  exclusive_ip
    boolean    Whether a dedicated IP address is used.
     - **true**: A dedicated IP address is used.
     - **false**: No dedicated IP addresses are used.
  region
    string    Region ID. This parameter is carried when a domain name is added to WAF on the management console. This parameter is left blank when a domain name is added to WAF using an API.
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
    string    **Definition**
    Type of the origin server address: IPv4 or IPv6.
    **Constraints**
    N/A
    **Range**
    - ipv4 
    - ipv6
    
    **Default Value**
    N/A
  server.[N].vpc_id
    string    VPC ID. You can query the VPC ID in the following way:
     - **1**. Query the name of the VPC where the dedicated engine (instance) is provisioned. To do so, log in to the WAF console and choose **Instance Management** > **Dedicated Engine**, locate the target instance, and check the **VPC** and **Subnet** column. The VPC name is displayed in the VPC and subnet columns.
     - **2**. Go to the VPC console and choose **Virtual Private Cloud** > **My VPCs**. You can copy the ID next to the VPC name or click the VPC name and copy the ID in the **VPC Information** area.
  enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_code": "1b18879b9d064f8bbcbf8abce7294cac",
  "access_status": 0,
  "description": "",
  "exclusive_ip": false,
  "flag": {
    "cname": "new",
    "ipv6": "false",
    "is_dual_az": "true",
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostid": "31af669f567246c289771694f2112289",
  "hostname": "www.demo.com",
  "id": "31af669f567246c289771694f2112289",
  "paid_type": "prePaid",
  "policyid": "41cba8aee2e94bcdbf57460874205494",
  "protect_status": 0,
  "proxy": false,
  "region": "cn-north-4",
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
  "timestamp": 1650527546454,
  "waf_type": "cloud",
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
