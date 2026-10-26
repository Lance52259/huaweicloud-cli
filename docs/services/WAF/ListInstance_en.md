# ListInstance

This API is used to query the list of dedicated WAF instances. Dedicated WAF instances are supported only in some regions, including: CN North-Beijing4, CN East-Shanghai1, CN South-Guangzhou, CN South-Shenzhen, CN-Hong Kong, AP-Bangkok, and AP-Singapore

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/premium-waf/instance`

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
  --instancename
    optional    string    query    **Definition**
    Name of the dedicated WAF instance for fuzzy query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --page
    optional    integer    query    **Definition**
    Page number of the data to be returned in a query.
    **Constraints**
    N/A
    **Range**
    The valid range of **page** depends on the total data volume and the value of **pagesize**. The value cannot be greater than the total number of pages.
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of results per page in a query.
    **Constraints**
    N/A
    **Range**
    [0, Total data volume]
    **Default Value**
    10
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListInstance --skeleton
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
    "instancename": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of dedicated engine instances.
  purchased
    boolean    Whether any dedicated engine has been purchased.
  items.[N].id
    string    ID of the dedicated engine instance.
  items.[N].instancename
    string    Name of the dedicated engine instance.
  items.[N].region
    string    Region ID of a dedicated engine instance.
  items.[N].zone
    string    AZ ID.
  items.[N].arch
    string    CPU architecture.
  items.[N].cpu_flavor
    string    ECS specifications.
  items.[N].vpc_id
    string    ID of the VPC where the dedicated engine instance is located.
  items.[N].subnet_id
    string    Subnet ID of the VPC where the dedicated engine instance is located.
  items.[N].service_ip
    string    Service plane IP address of the dedicated engine instance.
  items.[N].security_group_ids.[N]
    array<string>    Security group for the dedicated engine.
  items.[N].status
    integer    **Definition**
    Billing status of the dedicated engine instance.
    **Constraints**
    N/A
    **Range**
     - **0**: normal
     - **1**: frozen. Resources and data are retained, but you cannot use the cloud service.
     - **2**: terminated. Resources and data will be cleared.
    **Default Value**
    N/A
  items.[N].run_status
    integer    **Definition**
    Running status of the dedicated engine instance.
    **Constraints**
    N/A
    **Range**
     - **0**: creating
     - **1**: running
     - **2**: deleting
     - **3**: deleted
     - **4**: creation failed
     - **5**: frozen
     - **6**: abnormal
     - **7**: being updated
     - **8**: update failed
    **Default Value**
    N/A
  items.[N].access_status
    integer    **Definition**
    Dedicated engine access status.
    **Constraints**
    N/A
    **Range**
    - **0**: Inaccessible
    - **1**: Accessible
    
    **Default Value**
    N/A
  items.[N].upgradable
    integer    Whether the dedicated engine can be upgraded (**0**: Non-upgradable. **1**: Upgradable).
  items.[N].cloudServiceType
    string    Cloud service code. This field is used only as a tag. You can ignore it.
  items.[N].resourceType
    string    Cloud service resource type. This field is used only as a tag. You can ignore it.
  items.[N].resourceSpecCode
    string    Cloud service resource code. This field is used only as a tag. You can ignore it.
  items.[N].specification
    string    Dedicated engine ECS flavor, for example, 8 vCPUs | 16 GB.
  items.[N].hosts.[N].id
    string    Protected domain name ID.
  items.[N].hosts.[N].hostname
    string    Protected domain name.
  items.[N].serverId
    string    ID of the ECS hosting the dedicated engine.
  items.[N].create_time
    integer    Time when an engine instance was created.
  items.[N].instance_name
    string    Name of the dedicated engine instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "access_status": 1,
      "arch": "x86",
      "cloudServiceType": "hws.service.type.waf",
      "cpu_flavor": "Si2.2xlarge.2",
      "create_time": 1649217360674,
      "hosts": [
        {
          "hostname": "demo.www.com",
          "id": "c3be17bbe3a641c7a1ded6019c377402"
        }
      ],
      "id": "0619871acb764d48a112695e8f7cbb10",
      "instance_name": "0412elb",
      "region": "region-01-7",
      "resourceSpecCode": "waf.instance.enterprise",
      "resourceType": "hws.resource.type.waf.instance",
      "run_status": 2,
      "security_group_ids": [
        "34287bdb-7aba-471a-b041-27427f1af76a"
      ],
      "serverId": "477353dc-8687-4bf4-b45b-1d7fee74fa63",
      "service_ip": "192.168.10.68",
      "specification": "8vCPUs | 16GB",
      "status": 0,
      "subnet_id": "74d1b5a6-c7eb-4e9a-8372-181212552fcc",
      "upgradable": 0,
      "vpc_id": "13718074-a3f9-408d-82aa-3c41ef55e589",
      "zone": "region-01-7a"
    }
  ],
  "purchased": true,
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
