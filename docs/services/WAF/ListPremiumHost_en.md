# ListPremiumHost

This API is used to query the domain names protected by dedicated WAF instances.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/premium-waf/host`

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
    optional    string    query    Domain name.
  --page
    optional    string    query    Page number of the data to be returned in a query. The default value is 1, indicating that data on the first page is returned.
  --pagesize
    optional    string    query    Number of results on each page in a pagination query. The value range is 1 to 100. The default value is **10**, indicating that each page contains 10 results. To query all domain names at once, set this parameter to **-1**.
  --policyname
    optional    string    query    Policy name.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListPremiumHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListPremiumHost --skeleton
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
    "page": "value",
    "pagesize": "value",
    "policyname": "value",
    "protect_status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListPremiumHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of protected domain names
  items.[N].id
    string    Domain name ID.
  items.[N].hostname
    string    Domain name.
  items.[N].extend.{*}
    string    Extended field, which is used to store some configuration information of the protected domain name.
  items.[N].region
    string    Region ID. This parameter is carried when a domain name is added to WAF on the management console. This parameter is left blank when a domain name is added to WAF using an API.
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
  items.[N].description
    string    Domain name description.
  items.[N].policyid
    string    ID of the protection policy initially used for the domain name. You can call the **ListPolicy** API to obtain it.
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
  items.[N].web_tag
    string    Website name, which is the website name displayed on the domain name details page on the WAF console.
  items.[N].hostid
    string    Domain name ID, which is the same as the value of **id** and is a redundant field.
  items.[N].enterprise_project_id
    string    Enterprise project ID.
  items.[N].pool_ids.[N]
    array<string>    The dedicated engine group the domain name belongs to. This field is returned when the cloud load balancer access mode is used.
  items.[N].loadbalancer_id
    string    ELB load balancer ID. This field is returned when the cloud load balancer access mode is used.
  items.[N].protocol_port
    integer    Service port. This field is returned when the cloud load balancer access mode is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "access_status": 0,
      "description": "",
      "extend": {},
      "flag": {
        "pci_3ds": "false",
        "pci_dss": "false"
      },
      "hostid": "ee896796e1a84f3f85865ae0853d8974",
      "hostname": "www.demo.com",
      "id": "ee896796e1a84f3f85865ae0853d8974",
      "policyid": "df15d0eb84194950a8fdc615b6c012dc",
      "protect_status": 1,
      "region": "cn-north-4"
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
