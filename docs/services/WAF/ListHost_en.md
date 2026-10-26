# ListHost

This API is used to query the list of domain names protected in cloud mode.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/instance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
  --hostname
    optional    string    query    Domain name to be queried. If this parameter is not specified, all protected domain names in cloud mode are queried by default.
  --page
    optional    integer    query    Page number of the data to be returned in a query. The default value is 1, indicating that data on the first page is returned.
  --pagesize
    optional    integer    query    Number of results on each page in a pagination query. The value range is 1 to 100. The default value is **10**, indicating that each page contains 10 results. To query all domain names at once, set this parameter to **-1**.
  --policyname
    optional    string    query    Protection policy name. It specifies the policy used for querying domain names it protects. This parameter is optional.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListHost --skeleton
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
    "page": 1,
    "pagesize": 1,
    "policyname": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of domain names protected with cloud WAF
  items.[N].id
    string    Domain name ID.
  items.[N].hostid
    string    Domain name ID.
  items.[N].region
    string    Region ID. This parameter is carried when a domain name is added to WAF on the management console. This parameter is left blank when a domain name is added to WAF using an API.
  items.[N].description
    string    Domain name description. This parameter is optional.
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
    string    Type of the origin server address: IPv4 or IPv6.
  items.[N].type
    integer    WAF deployment mode. The default value is **1**. Currently, only the reverse proxy is supported. This parameter is redundant.
  items.[N].proxy
    boolean    Whether the protected domain name uses a proxy.
    - **false**: No proxies are used.
    - **true**: At least one proxy is used.
  items.[N].hostname
    string    Domain name added to cloud WAF.
  items.[N].access_code
    string    CNAME prefix. A complete CNAME domain name consists of the access code and CNAME suffix.
  items.[N].policyid
    string    Protection policy ID.
  items.[N].timestamp
    integer    Time the domain name is added to WAF.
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
  items.[N].exclusive_ip
    boolean    Whether a dedicated IP address is used.
     - **true**: A dedicated IP address is used.
     - **false**: No dedicated IP addresses are used.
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
  items.[N].web_tag
    string    Website name, which is the website name displayed on the domain name details page on the WAF console.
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
  items.[N].enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "access_code": "7d06456ffaexxxxxxxxxxx281bc13b",
      "access_status": 0,
      "description": "e",
      "enterprise_project_id": "0",
      "exclusive_ip": false,
      "flag": {
        "cname": "new",
        "ipv6": "false",
        "is_dual_az": "true",
        "pci_3ds": "false",
        "pci_dss": "false"
      },
      "hostid": "d0a4bc2f74e3407388a50243af700305",
      "hostname": "www.demo.com",
      "id": "d0a4bc2f74e3407388a50243af700305",
      "paid_type": "prePaid",
      "policyid": "bb2124fabe6f42ff9fe4770eeccb2670",
      "protect_status": 1,
      "proxy": false,
      "region": "cn-north-4",
      "server": [
        {
          "address": "www.test.com",
          "back_protocol": "HTTPS",
          "front_protocol": "HTTPS",
          "port": 8080,
          "type": "ipv4",
          "weight": 1
        }
      ],
      "timestamp": 1642648030687,
      "type": 1,
      "web_tag": "iii"
    }
  ],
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
