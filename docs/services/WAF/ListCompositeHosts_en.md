# ListCompositeHosts

This API is used to query the list of protection domain names.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/composite-waf/host`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). The default value is 0, which indicates the default enterprise project. To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    
    Default value: **0**.
  --hostname
    optional    string    query    Domain name.
  --is_https
    optional    boolean    query    Whether HTTPS is used for the domain name.
  --page
    optional    integer    query    Page number of the data to be returned in a query. The default value is 1, indicating that data on the first page is returned.
  --pagesize
    optional    integer    query    Number of results on each page in a pagination query. The value range is 1 to 100. The default value is **10**, indicating that each page contains 10 results. To query all domain names at once, set this parameter to **-1**.
  --policyname
    optional    string    query    Protection policy name.
  --protect_status
    optional    integer    query    **Definition**
    Domain name protection status.
    **Constraints**
    N/A
    **Range**
     - **-1**: WAF protection is bypassed. Requests are directly sent to backend servers without passing through WAF.
     - **0**: WAF protection is suspended. WAF only forwards requests for the domain name but does not detect attacks.
     - **1**: WAF protection is enabled. WAF detects attacks based on the configured policy.
    **Default Value**
    N/A
  --waf_type
    optional    string    query    WAF mode of the domain name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListCompositeHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListCompositeHosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "hostname": "value",
    "is_https": true,
    "page": 1,
    "pagesize": 1,
    "policyname": "value",
    "protect_status": 1,
    "waf_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListCompositeHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of protected domain names.
  cloud_total
    integer    Number of domain names protected in cloud mode.
  premium_total
    integer    Number of domain names protected in dedicated mode.
  items.[N].id
    string    Domain name ID.
  items.[N].hostid
    string    Domain name ID.
  items.[N].hostname
    string    Domain name added to cloud WAF.
  items.[N].policyid
    string    Policy ID.
  items.[N].access_code
    string    CNAME prefix. A complete CNAME domain name consists of the access code and CNAME suffix.
  items.[N].protect_status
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
  items.[N].access_status
    integer    **Definition**
    Domain name access status.
    **Constraints**
    N/A
    **Range**
    - **0**: Inaccessible
    - **1**: Accessible
    
    **Default Value**
    N/A
  items.[N].proxy
    boolean    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
  items.[N].timestamp
    integer    Time the domain name is added to WAF.
  items.[N].paid_type
    string    **Definition**
    Package payment mode. The value of this parameter specifies the billing mode of the package.
    **Constraints**
    N/A
    **Range**
     - **prePaid**: yearly/monthly billing
     - **postPaid**: pay-per-use billing
    
    **Default Value**
    prePaid
  items.[N].flag.pci_3ds
    string    Whether to enable PCI 3DS compliance check.
     - **true**: enabled
     - **false**: disabled
  items.[N].flag.pci_dss
    string    Whether to enable PCI DSS compliance check.
     - **true**: enabled
     - **false**: disabled
  items.[N].flag.cname
    string    **old**: The old CNAME record is used. **new**: The new CNAME record is used.
  items.[N].flag.is_dual_az
    string    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  items.[N].flag.ipv6
    string    Whether IPv6 is enabled for the domain name.
     - **true**: enabled
     - **false**: disabled
  items.[N].waf_type
    string    WAF mode used for the domain name. **cloud** indicates the cloud mode, and **premium** indicates the dedicated mode.
  items.[N].web_tag
    string    Website name, which is the website name displayed on the domain name details page on the WAF console.
  items.[N].access_progress.[N].step
    integer    Step.
     - **1**: Whitelist the WAF IP addresses.
     - **2**: Test connectivity.
     - **3**: Modify DNS resolution.
  items.[N].access_progress.[N].status
    integer    **Definition**
    Completion status of the corresponding step.
    **Constraints**
    N/A
    **Range**
     - **0**: The step is not finished.
     - **1**: The step is finished.
    **Default Value**
    N/A
  items.[N].premium_waf_instances.[N].id
    string    Engine instance ID.
  items.[N].premium_waf_instances.[N].name
    string    Engine instance name.
  items.[N].premium_waf_instances.[N].accessed
    boolean    Whether the engine instance has been connected. **false**: not connected; **true**: connected.
  items.[N].description
    string    Domain name description.
  items.[N].exclusive_ip
    boolean    Whether a dedicated IP address is used.
     - **true**: A dedicated IP address is used.
     - **false**: No dedicated IP addresses are used.
  items.[N].region
    string    Region ID. This parameter is carried when a domain name is added to WAF on the management console. This parameter is left blank when a domain name is added to WAF using an API.
  items.[N].server.[N].front_protocol
    string    **Definition**
    Protocol used by the client to access the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    
    **Default Value**
    N/A
  items.[N].server.[N].back_protocol
    string    **Definition**
    Protocol used by WAF to forward client requests to the origin server of the protected domain name.
    **Constraints**
    N/A
    **Range**
     - **HTTP**: HTTP protocol
     - **HTTPS**: HTTPS protocol
    
    **Default Value**
    N/A
  items.[N].server.[N].weight
    integer    Weight of the origin server. The load balancing algorithm allocates requests to the origin server based on the weight. The default value is **1**. This parameter is not required for cloud mode.
  items.[N].server.[N].address
    string    IP address of origin server accessed by the client.
  items.[N].server.[N].port
    integer    Port used by WAF to forward client requests to the origin server.
  items.[N].server.[N].type
    string    **Definition**
    Type of the origin server address: IPv4 or IPv6.
    **Constraints**
    N/A
    **Range**
    - ipv4 
    - ipv6
    
    **Default Value**
    N/A
  items.[N].server.[N].vpc_id
    string    VPC ID. You can query the VPC ID in the following way:
     - **1**. Query the name of the VPC where the dedicated engine (instance) is provisioned. To do so, log in to the WAF console and choose **Instance Management** > **Dedicated Engine**, locate the target instance, and check the **VPC** and **Subnet** column. The VPC name is displayed in the VPC and subnet columns.
     - **2**. Go to the VPC console and choose **Virtual Private Cloud** > **My VPCs**. You can copy the ID next to the VPC name or click the VPC name and copy the ID in the **VPC Information** area.
  items.[N].enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_total": 1,
  "items": [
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
      "timestamp": 1650527546454,
      "waf_type": "cloud",
      "web_tag": ""
    }
  ],
  "premium_total": 0,
  "total": 1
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
