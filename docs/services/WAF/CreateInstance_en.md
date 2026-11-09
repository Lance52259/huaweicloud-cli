# CreateInstance

This API is used to create a dedicated WAF instance. Regions where dedicated instances are supported: CN East-Qingdao, ME-Riyadh, CN North-Beijing1, CN North-Beijing4, CN North-Ulanqab1, CN East-Shanghai1, CN East-Shanghai2, CN South-Guangzhou, CN South-Shenzhen, CN-Hong Kong, CN Southwest-Guiyang1, AP-Bangkok, AP-Singapore, AF-Johannesburg, and TR-Istanbul. Regions where ECS-type dedicated instances are supported: CN North-Beijing4, CN East-Shanghai1, CN South-Guangzhou, CN-Hong Kong, AP-Bangkok, and AP-Singapore.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/premium-waf/instance`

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
  --arch
    required    string    body    CPU architecture of the dedicated WAF instance, for example, x86 or Arm.
  --available_zone
    required    string    body    AZ where the dedicated engine is to be created, for example, **cn-north-4a** indicates AZ 1 in region CN North-Beijing4.
  --count
    required    integer    body    Number of dedicated engines you apply for.
  --instancename
    required    string    body    Prefix of the dedicated engine name.
  --region
    required    string    body    Region where the dedicated engine is to be created, for example, CN Beijing4 (cn-north-4).
  --security_group.[N]
    required    array<string>    body    ID of the security group where the dedicated engine belongs. You can call the **ListSecurityGroups** API of the VPC service to query all security groups and check the corresponding ID. If an enterprise project is associated with the dedicated engine, you need to specify the enterprise project ID when calling the API.
  --specification
    required    string    body    Specifications of the dedicated WAF instance.
     - **waf.instance.enterprise**: enterprise edition, which maps to specification WI-500 on the console.
     - **waf.instance.professional**: professional edition, which maps to specification WI-100 on the console.
  --subnet_id
    required    string    body    ID of the VPC subnet where the dedicated engine is located. You can call the **ListSubnets** API of the VPC service to query all VPC subnets and check the corresponding ID. If an enterprise project is associated with the dedicated engine, you need to specify the enterprise project ID when calling the API.
  --vpc_id
    required    string    body    ID of the VPC where the dedicated engine is located. You can call the **ListVpcs** API of the VPC service to query all VPCs and check the corresponding ID. If an enterprise project is associated with the dedicated engine, you need to specify the enterprise project ID when calling the API.
  --anti_affinity
    optional    boolean    body    Whether to enable anti-affinity. Only instances of the ECS type support this feature.
  --chargemode
    optional    integer    body    Billing mode. Currently, only pay-per-use billing is supported. (30)
  --cpu_flavor
    optional    string    body    Flavor of the ECS for deploying the dedicated WAF instance. This parameter is optional when you create a dedicated engine of the network interface type. This parameter is mandatory when you create a dedicated engine of the ECS type. For specifications of dedicated WAF engines of the ECS type, check them on the WAF console, for example, ECS specifications of 8 vCPUs and 32 GB.
  --res_tenant
    optional    boolean    body    Whether the instance type is network interface. The default value is **false**.
    - **true**: network interface
     - **false**: ECS
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].value
    optional    string    body    Tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "anti_affinity": true,
    "arch": "string",
    "available_zone": "string",
    "chargemode": 0,
    "count": 0,
    "cpu_flavor": "string",
    "instancename": "string",
    "region": "string",
    "res_tenant": true,
    "security_group": [
      {}
    ],
    "specification": "string",
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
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
hcloud WAF CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Engine instance ID.
  instances.[N].name
    string    Engine instance name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "id": "50a6b6c9bdb643f9a8038976fc58ad02",
      "name": "demo-6wvl"
    }
  ]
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
