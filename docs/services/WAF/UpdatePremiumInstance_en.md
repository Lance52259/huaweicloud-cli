# UpdatePremiumInstance

This API is used to perform operations on a dedicated WAF instance.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/premium-waf/instance/{{instance_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    ID of the dedicated WAF engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    required    string    body    **Definition**
    Name of operation you want to perform for the dedicated engine. Currently, **upgrade** (upgrade), **rollback** (rollback after upgrade), and **security_groups** (security group change) are supported.
    **Constraints**
    N/A
    **Range**
    - upgrade
    - rollback
    - security_groups
    **Default Value**
    N/A
  --params.[N]
    optional    array<string>    body    **Definition**
     Request parameters. You do not need to set this parameter when the operation is **upgrade** or **rollback**. When the operation is **security_groups**, the parameter is the security group ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdatePremiumInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdatePremiumInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "params": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdatePremiumInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    ID of the dedicated WAF engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instancename
    string    **Definition**
    Name of the dedicated WAF engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  serverId
    string    **Definition**
    ID of the ECS hosting the dedicated engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  region
    string    **Definition**
    Region code.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  zone
    string    **Definition**
    AZ code.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  arch
    string    **Definition**
    CPU architecture code.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  cpu_flavor
    string    **Definition**
    ECS flavor code.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  vpc_id
    string    **Definition**
    ID of the VPC where the dedicated engine is located.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  subnet_id
    string    **Definition**
    Subnet ID of the VPC where the dedicated engine is located.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  service_ip
    string    **Definition**
    Service plane IP address of the dedicated engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  service_ipv6
    string    **Definition**
    IPv6 address of the service plane of the dedicated engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  floatIp
    string    **Definition**
    Management plane IP address of the dedicated engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  security_group_ids.[N]
    array<string>    **Definition**
    The security group bound to the ECS housing the dedicated engine instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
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
  run_status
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
  access_status
    integer    **Definition**
    Dedicated engine access status.
    **Constraints**
    N/A
    **Range**
    - **0**: Inaccessible
    - **1**: Accessible
    
    **Default Value**
    N/A
  upgradable
    integer    **Definition**
    Whether the dedicated engine can be upgraded (**0**: Non-upgradable. **1**: Upgradable).
    **Constraints**
    N/A
    **Range**
     - **0**: not upgradeable
     - **1**: upgradeable
    
    **Default Value**
    N/A
  cloudServiceType
    string    **Definition**
    Cloud service code.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  resourceType
    string    **Definition**
    Cloud service resource type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  resourceSpecCode
    string    **Definition**
    Cloud service resource code.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  specification
    string    **Definition**
    Dedicated engine ECS flavor, for example, 8 vCPUs | 16 GB.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  hosts.[N].id
    string    Protected domain name ID.
  hosts.[N].hostname
    string    Protected domain name.
  volume_type
    string    **Definition**
    Storage type (optional).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  cluster_id
    string    **Definition**
    ID of the storage resource pool. This parameter is optional.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  pool_id
    string    **Definition**
    ID of the WAF group to which the dedicated engine belongs (applicable only to the dedicated mode).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  charge_mode
    integer    **Definition**
    Billing mode. **0**: yearly/monthly; **1**: pay-per-use.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_status": 0,
  "arch": "x86",
  "charge_mode": 0,
  "cloudServiceType": "hws.service.type.waf",
  "cpu_flavor": "c6.large.4",
  "id": "9ea89e662ba940af932258f510c3cfaf",
  "instancename": "60102527-SVqO",
  "region": "cn-north-7",
  "resourceSpecCode": "waf.instance.professional",
  "resourceType": "hws.resource.type.waf.instance",
  "run_status": 1,
  "security_group_ids": [
    "06294861-8747-42d2-a770-0a6a5dc0df58"
  ],
  "serverId": "e10ceb6a-c59d-4671-88b1-f2ceaccf28da",
  "service_ip": "10.0.1.14",
  "specification": "2vCPUs | 8GB",
  "status": 0,
  "subnet_id": "66d467e1-8826-43e1-8236-62383f0fe4b3",
  "upgradable": 1,
  "vpc_id": "0c32b303-70fc-4afa-bb4e-ec3de412103f",
  "zone": "cn-north-7c"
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
