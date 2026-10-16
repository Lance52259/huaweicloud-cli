# ShowInstance

This API is used to query the details about a specified instance.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for [querying all instances](ListInstancesDetails.xml) to obtain it. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RabbitMQ ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_user
    string    **Definition**:
    Authentication username.
    **Range**:
    N/A
  broker_num
    integer    **Definition**:
    Number of brokers.
    **Range**:
    - **1**
    - **3**
    - **5**
    - **7**
  name
    string    **Definition**:
    Instance name.
    **Range**:
    N/A
  engine
    string    **Definition**:
    Engine type.
    **Range**:
    **rabbitmq**: RabbitMQ engine.
  engine_version
    string    **Definition**
    Message engine version.
    **Range**
    [- **3.8.35**](tag:hws,hws_hk,hws_eu,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,srg)
    [- **3.12.13**](tag:srg)
    [- **3.13.7**](tag:dt)
    [- **AMQP-0-9-1**](tag:hws,hws_hk,hws_eu)
  specification
    string    **Definition**:
    Instance flavor.
    **Range**:
    - Single-node instance: VM flavor is returned.
    - Cluster instance: VM flavor and number of brokers are returned.
  storage_space
    integer    **Definition**:
    Message storage space, in GB.
    **Range**:
    N/A
  used_storage_space
    integer    **Definition**:
    Used message storage space, in GB.
    **Range**:
    N/A
  dns_enable
    boolean    **Definition**:
    Whether to enable domain name access to an instance.
    **Range**:
    - **true**: yes
    - **false**: no
  connect_address
    string    **Definition**:
    Instance IP address for private access.
    **Range**:
    N/A
  connect_domain_name
    string    **Definition**:
    Instance domain name for private access.
    **Range**:
    N/A
  public_connect_address
    string    **Definition**:
    Instance IP address for public access.
    **Range**:
    N/A
  public_connect_domain_name
    string    **Definition**:
    Instance domain name for public access.
    **Range**:
    N/A
  port
    integer    **Definition**:
    Instance port.
    **Range**:
    N/A
  status
    string    **Definition**
    Instance status.
    **Range**
    [For details, see [Instance Status](rabbitmq-api-180514012.xml).](tag:hws,hws_eu,hws_hk,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,dt)[ For details, see [Instance Status](kafka-api-180514012.xml).](tag:hcs)
  description
    string    **Definition**:
    Instance description.
    **Range**:
    N/A
  instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
    N/A
  resource_spec_code
    string    **Definition**
    Resource specification ID.
    **Range**
    -[ **dms.instance.rabbitmq.single.c3.2u4g**: single-node RabbitMQ instance, 2 vCPUs 4 GB (VM specifications)
    - **dms.instance.rabbitmq.single.c3.4u8g**: single-node RabbitMQ instance, 4 vCPUs 8 GB (VM specifications)
    - **dms.instance.rabbitmq.single.c3.8u16g**: single-node RabbitMQ instance, 8 vCPUs 16 GB (VM specifications)
    - **dms.instance.rabbitmq.single.c3.16u32g**: single-node RabbitMQ instance, 16 vCPUs 32 GB (VM specifications)
    - **dms.instance.rabbitmq.cluster.c3.4u8g.3**: cluster RabbitMQ instance, 4 vCPUs 8 GB (VM specifications), 3 nodes
    - **dms.instance.rabbitmq.cluster.c3.4u8g.5**: cluster RabbitMQ instance, 4 vCPUs 8 GB (VM specifications), 5 nodes
    - **dms.instance.rabbitmq.cluster.c3.4u8g.7**: cluster RabbitMQ instance, 4 vCPUs 8 GB (VM specifications), 7 nodes
    - **dms.instance.rabbitmq.cluster.c3.8u16g.3**: cluster RabbitMQ instance, 8 vCPUs 16 GB (VM specifications), 3 nodes
    - **dms.instance.rabbitmq.cluster.c3.8u16g.5**: cluster RabbitMQ instance, 8 vCPUs 16 GB (VM specifications), 5 nodes
    - **dms.instance.rabbitmq.cluster.c3.8u16g.7**: cluster RabbitMQ instance, 8 vCPUs 16 GB (VM specifications), 7 nodes
    - **dms.instance.rabbitmq.cluster.c3.16u32g.3**: cluster RabbitMQ instance, 16 vCPUs 32 GB (VM specifications), 3 nodes
    - **dms.instance.rabbitmq.cluster.c3.16u32g.5**: cluster RabbitMQ instance, 16 vCPUs 32 GB (VM specifications), 5 nodes
    - **dms.instance.rabbitmq.cluster.c3.16u32g.7**: cluster RabbitMQ instance, 16 vCPUs 32 GB (VM specifications), 7 nodes](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,hk_tm,sbc,ax,hk_sbc,dt)
  charging_mode
    integer    **Definition**:
    Billing mode.
    **Range**:
    - **1**: Pay-per-use
    - **0**: Yearly/Monthly
  vpc_id
    string    **Definition**:
    VPC ID.
    **Range**:
    N/A
  vpc_name
    string    **Definition**:
    VPC name.
    **Range**:
    N/A
  created_at
    string    **Definition**:
    Time when the creation is complete. The time is in the format of timestamp, that is, the offset milliseconds from 1970-01-01 00:00:00 UTC to the specified time.
    **Range**:
    N/A
  user_id
    string    **Definition**:
    User ID.
    **Range**:
    N/A
  user_name
    string    **Definition**:
    Username.
    **Range**:
    N/A
  order_id
    string    **Definition**:
    Indicates an order ID. This parameter has a value only when the billing mode is yearly/monthly mode.
    **Range**:
    N/A
  maintain_begin
    string    **Definition**:
    Time at which the maintenance window starts. The format is HH:mm:ss.
    **Range**:
    N/A
  maintain_end
    string    **Definition**:
    Time at which the maintenance window ends. The format is HH:mm:ss.
    **Range**:
    N/A
  enable_publicip
    boolean    **Definition**:
    Indicates whether to enable public access for a RabbitMQ instance.
    **Range**:
    - **true**: yes
    - **false**: no
  publicip_address
    string    **Definition**:
    Indicates the EIP bound to a RabbitMQ instance.
    
    The value of this parameter is **null** if public access is disabled.
    **Range**:
    N/A
  publicip_id
    string    **Definition**:
    Indicates the ID of the EIP bound to a RabbitMQ instance.
    
    The value of this parameter is **null** if public access is disabled.
    **Range**:
    N/A
  management_connect_address
    string    **Definition**:
    Management address of a RabbitMQ instance.
    **Range**:
    N/A
  management_connect_domain_name
    string    **Definition**:
    Management domain name of a RabbitMQ instance.
    **Range**:
    N/A
  public_management_connect_address
    string    **Definition**:
    Public management address of a RabbitMQ instance.
    **Range**:
    N/A
  public_management_connect_domain_name
    string    **Definition**:
    Public management domain name of a RabbitMQ instance.
    **Range**:
    N/A
  ssl_enable
    boolean    **Definition**:
    Whether security authentication is enabled.
    **Range**:
    - **true**: yes
    - **false**: no
  enterprise_project_id
    string    **Definition**:
    Enterprise project ID.
    **Range**:
    N/A
  is_logical_volume
    boolean    **Definition**:
    Distinguishes old instances from new instances during instance capacity expansion.
    **Range**:
    - **true**: New instance, which allows dynamic disk capacity expansion without restarting the instance.
    - **false**: Some old instance, which does not support disk capacity expansion.
  extend_times
    integer    **Definition**
    Times of scaling up the instance disk.
    **Range**
    N/A
  type
    string    **Definition**:
    Instance type.
    **Range**:
    - **single**: single-node
    - **cluster**: cluster
  product_id
    string    **Definition**:
    Product ID.
    **Range**:
    N/A
  security_group_id
    string    **Definition**:
    Security group ID.
    **Range**:
    N/A
  security_group_name
    string    **Definition**:
    Name of the tenant security group.
    **Range**:
    N/A
  subnet_id
    string    **Definition**:
    Subnet ID.
    **Range**:
    N/A
  available_zones.[N]
    array<string>    **Definition**:
    AZ ID.
    **Range**:
    N/A
  available_zone_names.[N]
    array<string>    **Definition**:
    AZ name.
    **Range**:
    N/A
  total_storage_space
    integer    **Definition**:
    Total message storage space, in GB.
    **Range**:
    N/A
  storage_resource_id
    string    **Definition**:
    Storage resource ID.
    **Range**:
    N/A
  storage_spec_code
    string    **Definition**:
    I/O specification.
    **Range**:
    N/A
  ipv6_enable
    boolean    **Definition**:
    Whether IPv6 is enabled.
    **Range**:
    - **true**: yes
    - **false**: no
  ipv6_connect_addresses.[N]
    array<string>    **Definition**:
    IPv6 connection address.
  tags.[N].key
    string    **Definition**
    Tag key.
    **Constraints**
    - Cannot be left blank.
    
    - Must be unique for the same instance.
    
    - Can contain 1 to 128 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start with **_sys_**
    
    - Cannot start or end with a space.
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N].value
    string    **Definition**
    Tag value.
    **Constraints**
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    **Range**
    N/A
    **Default Value**
    N/A
  service_type
    string    **Definition**
    Service type.
    **Range**
    advanced
  storage_type
    string    **Definition**
    Storage type.
    **Range**
    hec
  disk_encrypted
    boolean    **Definition**
    Whether disk encryption is enabled.
    **Range**
    - **true**: Yes
    - **false**: No
  disk_encrypted_key
    string    **Definition**
    Disk encryption key. If disk encryption is not enabled, this parameter is left blank.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_user": "string",
  "available_zone_names": [
    "string"
  ],
  "available_zones": [
    "string"
  ],
  "broker_num": 1,
  "charging_mode": 0,
  "connect_address": "string",
  "connect_domain_name": "string",
  "created_at": "string",
  "description": "string",
  "disk_encrypted": true,
  "disk_encrypted_key": "string",
  "dns_enable": true,
  "enable_publicip": true,
  "engine": "string",
  "engine_version": "string",
  "enterprise_project_id": "string",
  "extend_times": 0,
  "instance_id": "string",
  "ipv6_connect_addresses": [
    "string"
  ],
  "ipv6_enable": true,
  "is_logical_volume": true,
  "maintain_begin": "string",
  "maintain_end": "string",
  "management_connect_address": "string",
  "management_connect_domain_name": "string",
  "name": "string",
  "order_id": "string",
  "port": 0,
  "product_id": "string",
  "public_connect_address": "string",
  "public_connect_domain_name": "string",
  "public_management_connect_address": "string",
  "public_management_connect_domain_name": "string",
  "publicip_address": "string",
  "publicip_id": "string",
  "resource_spec_code": "string",
  "security_group_id": "string",
  "security_group_name": "string",
  "service_type": "string",
  "specification": "string",
  "ssl_enable": true,
  "status": "string",
  "storage_resource_id": "string",
  "storage_space": 0,
  "storage_spec_code": "string",
  "storage_type": "string",
  "subnet_id": "string",
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "total_storage_space": 0,
  "type": "single",
  "used_storage_space": 0,
  "user_id": "string",
  "user_name": "string",
  "vpc_id": "string",
  "vpc_name": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
