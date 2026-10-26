# ListInstancePools

This API is used to query the list of instance groups.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/premium-waf/pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --detail
    optional    boolean    query    **Definition**
    Whether to query instance group details.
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
  --name
    optional    string    query    **Definition**
    Instance group name for fuzzy query.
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
    [0,100]
    **Default Value**
    10
  --type
    optional    array<string>    query    **Definition**
    Instance group type.
    **Constraints**
    N/A
    **Range**
    - **elb**: basic ELB
    - **elb-v2**: ELB V2
    - **elb-shadow**: SaaS-based ELB
    - **standard-container**: dedicated engine group of reverse proxy (in the cloud, dedicated for service provider tenants)
    - **standard-cloud**: dedicated engine group of reverse proxy (in the cloud)
    - **standard**: dedicated engine group of reverse proxy (outside the cloud)
    - **detector-cloud**: dedicated engine group for out-of-path detection (in the cloud)
    - **detector**: dedicated engine group for out-of-path detection (outside the cloud)
    **Default Value**
    N/A
  --vpc_id
    optional    string    query    **Definition**
    ID of the VPC associated with the instance group.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListInstancePools --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListInstancePools --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "detail": true,
    "enterprise_project_id": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1,
    "type": [
      "value1"
    ],
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListInstancePools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Number of instance groups that meet the search criteria.
    **Range**
    N/A
  items.[N].id
    string    **Definition**
    Instance group ID, which uniquely identifies an instance group.
    **Range**
    N/A
  items.[N].name
    string    **Definition**
    Instance group name.
    **Range**
    N/A
  items.[N].region
    string    **Definition**
    Region where an instance group is located.
    **Range**
    N/A
  items.[N].type
    string    **Definition**
    Instance group type.
    **Range**
    - **elb**: basic ELB
    - **elb-v2**: ELB V2
    - **elb-shadow**: SaaS-based ELB
    - **standard-container**: dedicated engine group of reverse proxy (in the cloud, dedicated for service provider tenants)
    - **standard-cloud**: dedicated engine group of reverse proxy (in the cloud)
    - **standard**: dedicated engine group of reverse proxy (outside the cloud)
    - **detector-cloud**: dedicated engine group for out-of-path detection (in the cloud)
    - **detector**: dedicated engine group for out-of-path detection (outside the cloud)
  items.[N].vpc_id
    string    **Definition**
    ID of the VPC associated with the instance group.
    **Range**
    N/A
  items.[N].description
    string    **Definition**
    Instance group description.
    **Range**
    N/A
  items.[N].hosts.[N].id
    string    Resource ID.
  items.[N].hosts.[N].name
    string    Resource name.
  items.[N].hosts.[N].service_ip
    string    Engine instance IP address.
  items.[N].instances.[N].id
    string    Resource ID.
  items.[N].instances.[N].name
    string    Resource name.
  items.[N].instances.[N].service_ip
    string    Engine instance IP address.
  items.[N].enterprise_project_id
    string    **Definition**
    ID of the enterprise project associated with the instance group.
    **Range**
    - **0**: the default enterprise project.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
  items.[N].create_time
    integer    **Definition**
    Time when the instance group was created. The value is a Unix timestamp, in milliseconds.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "create_time": 0,
      "description": "description_3d330a56018a",
      "enterprise_project_id": "0",
      "hosts": [
        {
          "id": "id_98790a4990a1",
          "name": "www.test.com"
        }
      ],
      "id": "id_01fc8212735e",
      "instances": [
        {
          "id": "id_ee72b93b0f94",
          "name": "name_78b221e9a884",
          "service_ip": "1.1.1.1"
        }
      ],
      "name": "name_591ba3909d95",
      "region": "region_fda9ff0a2bbf",
      "type": "type_e26377ec3eef",
      "vpc_id": "vpc_id_175c24dd75fb"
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
