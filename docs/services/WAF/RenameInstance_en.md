# RenameInstance

This API is used to rename a dedicated WAF engine. Dedicated WAF instances are supported only in some regions, including: CN North-Beijing4, CN East-Shanghai1, CN South-Guangzhou, CN South-Shenzhen, CN-Hong Kong, AP-Bangkok, AP-Singapore

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/premium-waf/instance/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    ID of the dedicated WAF instance. You can call WAF **ListInstance** API to obtain IDs of all dedicated WAF instances.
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
  --instancename
    required    string    body    New name of the dedicated WAF engine.
```

## Examples

```bash
hcloud WAF RenameInstance --cli-profile=profileName --project_id=value --instance_id=value --instancename=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the dedicated engine instance.
  instancename
    string    Name of the dedicated engine instance.
  region
    string    Region ID of a dedicated engine instance.
  zone
    string    AZ ID.
  arch
    string    CPU architecture.
  cpu_flavor
    string    ECS specifications.
  vpc_id
    string    ID of the VPC where the dedicated engine instance is located.
  subnet_id
    string    Subnet ID of the VPC where the dedicated engine instance is located.
  service_ip
    string    Service plane IP address of the dedicated engine instance.
  security_group_ids.[N]
    array<string>    Security group for the dedicated engine.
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
    integer    Whether the dedicated engine can be upgraded (**0**: Non-upgradable. **1**: Upgradable).
  cloudServiceType
    string    Cloud service code. This field is used only as a tag. You can ignore it.
  resourceType
    string    Cloud service resource type. This field is used only as a tag. You can ignore it.
  resourceSpecCode
    string    Cloud service resource code. This field is used only as a tag. You can ignore it.
  specification
    string    Dedicated engine ECS flavor, for example, 8 vCPUs | 16 GB.
  serverId
    string    ID of the ECS hosting the dedicated engine.
  create_time
    integer    Time when an engine instance was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_status": 1,
  "arch": "x86",
  "cloudServiceType": "hws.service.type.waf",
  "cpu_flavor": "Si2.2xlarge.2",
  "create_time": 1649217360674,
  "id": "0619871acb764d48a112695e8f7cbb10",
  "instancename": "0412elb",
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
