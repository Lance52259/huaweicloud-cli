# CreatePool

This API is used to create an instance group.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/premium-waf/pool`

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
  --name
    required    string    body    **Definition**
    Instance group name, which is used to identify an instance group for easy management and identification.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
    **Default Value**
    N/A
  --region
    required    string    body    **Definition**
    Region where an instance group is located.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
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
    required    string    body    **Definition**
    ID of the VPC associated with the instance group. You can call the VPC **ListVpcs** API to obtain the VPC list and VPC ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Instance group description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreatePool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreatePool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "region": "string",
    "type": "string",
    "vpc_id": "string"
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
hcloud WAF CreatePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Instance group ID, which uniquely identifies an instance group.
    **Range**
    N/A
  name
    string    **Definition**
    Instance group name.
    **Range**
    N/A
  region
    string    **Definition**
    Region where an instance group is located.
    **Range**
    N/A
  type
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
  vpc_id
    string    **Definition**
    ID of the VPC associated with the instance group.
    **Range**
    N/A
  description
    string    **Definition**
    Instance group description.
    **Range**
    N/A
  hosts.[N].id
    string    Resource ID.
  hosts.[N].name
    string    Resource name.
  hosts.[N].service_ip
    string    Engine instance IP address.
  instances.[N].id
    string    Resource ID.
  instances.[N].name
    string    Resource name.
  instances.[N].service_ip
    string    Engine instance IP address.
  enterprise_project_id
    string    **Definition**
    ID of the enterprise project associated with the instance group.
    **Range**
    - **0**: the default enterprise project.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
  create_time
    integer    **Definition**
    Time when the instance group was created. The value is a Unix timestamp, in milliseconds.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1649217360674,
  "description": "Test instance group.",
  "enterprise_project_id": "0",
  "hosts": [],
  "id": "id_01fc8212735e",
  "instances": [],
  "name": "test",
  "region": "cn-north-4",
  "type": "elb",
  "vpc_id": "d7b6a5ff-6c53-4cd4-9d57-f20ee8753056"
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
