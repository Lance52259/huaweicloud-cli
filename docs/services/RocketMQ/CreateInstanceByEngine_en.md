# CreateInstanceByEngine

This API is used to create an instance[, and pay-per-use and yearly/monthly billing modes are supported](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,cmcc,ax).

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{engine}}/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    **Definition**
    Message engine.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    N/A
  --available_zones.[N]
    required    array<string>    body    **Definition**
    AZ ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --broker_num
    required    integer    body    **Definition**
    Number of brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --engine
    required    string    body    **Definition**
    Message engine type.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    N/A
  --engine_version
    required    string    body    **Definition**
    Message engine version.
    **Constraints**
    N/A
    **Range**
    [- **4.8.0**](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **5.x**](tag:hws,hws_eu,hws_hk,ctc,tm,sbc,hk_sbc,hk_tm,hcs,fcs,dt,hcs_oemout,srg)
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Instance name.
    **Constraints**
    An instance name starts with a letter, consists of 4 to 64 characters, and can contain only letters, digits, underscores (_), and hyphens (-).
    **Range**
    N/A
    **Default Value**
    N/A
  --product_id
    required    string    body    **Definition**
    RocketMQ instance flavors. [For x86-based flavors, the suffix is .x86; for Arm-based flavors, the suffix is .arm. **single**: single-node; **cluster**: cluster.](tag:hcs,fcs,hcs_oemout)
    
    **Constraints**
    N/A
    
    **Range**
    [If **type** is **single.basic**, select single-node flavors. If **type** is **cluster.basic**, select cluster flavors.](tag:dt)
    [- **c6.2u8g.cluster.x86** or **c6.2u8g.cluster.arm**: Max. 50 partitions and 100 consumer groups per broker](tag:fcs)
    [- **c6.4u8g.cluster.small**: Max. 2,000 topics and 2,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u8g.cluster**: Max. 4,000 topics and 4,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.4u16g.cluster.x86** or **c6.4u16g.cluster.arm**: Max. 100 partitions and 200 consumer groups per broker](tag:hcs,hcs_oemout)
    [- **c6.8u16g.cluster**: Max. 8,000 topics and 8,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.8u32g.cluster.x86** or **c6.8u32g.cluster.arm**: Max. 200 topics and 400 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **c6.12u24g.cluster**: Max. 12,000 topics and 12,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.16u64g.cluster.x86** or **c6.16u64g.cluster.arm**: Max. 300 topics and 600 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **c6.16u32g.cluster**: Max. 16,000 topics and 16,000 consumer groups per broker](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **c6.32u128g.cluster.x86** or **c6.32u128g.cluster.arm**: Max. 400 topics and 800 consumer groups per broker](tag:hcs,fcs,hcs_oemout)
    [- **rocketmq.b1.large.1**: RocketMQ 5.x basic edition single-node flavor, instance TPS 500](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.4**: RocketMQ 5.x basic edition cluster flavor, instance TPS 2,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.8**: RocketMQ 5.x basic edition cluster flavor, instance TPS 4,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.b2.large.12**: RocketMQ 5.x basic edition cluster flavor, instance TPS 6,000](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,srg)
    [- **rocketmq.p1.large.1**: RocketMQ 5.x professional edition single-node flavor, instance TPS 500](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.8**: RocketMQ 5.x professional edition cluster flavor, instance TPS 4,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.12**: RocketMQ 5.x professional edition cluster flavor, instance TPS 6,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.20**: RocketMQ 5.x professional edition cluster flavor, instance TPS 10,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.40**: RocketMQ 5.x professional edition cluster flavor, instance TPS 20,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.100**: RocketMQ 5.x professional edition cluster flavor, instance TPS 50,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.150**: RocketMQ 5.x professional edition cluster flavor, instance TPS 75,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.200**: RocketMQ 5.x professional edition cluster flavor, instance TPS 100,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    [- **rocketmq.p2.large.300**: RocketMQ 5.x professional edition cluster flavor, instance TPS 150,000](tag:hws,hws_eu,hws_hk,ctc,srg)
    
    **Default Value**
    N/A
  --security_group_id
    required    string    body    **Definition**
    Security group to which the instance belongs. You can call the API for querying security groups to obtain the security group ID. The security group ID is in the response body. For details, see *Virtual Private Cloud API Reference*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --storage_space
    required    integer    body    **Definition**
    Storage space, in GB.
    **Range**
    Different instance specifications support different storage configurations.
    [- RocketMQ 5.x single-node storage range: 100–30000](tag:dt)
    [- RocketMQ 5.x cluster storage range: 200–60000](tag:dt)
  --storage_spec_code
    required    string    body    **Definition**
    Storage I/O flavor.
    **Constraints**
    N/A
    **Range**
    - **dms.physical.storage.high.v2**: high I/O disk
    - **dms.physical.storage.ultra.v2**: ultra-high I/O disk
    [- **dms.physical.storage.general**: general-purpose SSD](tag:hws,hws_hk,dt,ctc,ax)
    [- **dms.physical.storage.extreme**: extreme SSD](tag:hws,hws_hk,dt,ctc,ax)
    **Default Value**
    N/A
  --subnet_id
    required    string    body    **Definition**
    Subnet information. You can call the API for querying subnets to obtain the subnet ID. The subnet ID is in the response body. For details, see *Virtual Private Cloud API Reference*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --vpc_id
    required    string    body    **Definition**
    VPC ID. You can call the API for querying VPCs to obtain the VPC ID. The VPC ID is in the response body. For details, see *Virtual Private Cloud API Reference*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --arch_type
    optional    string    body    **Definition**
    Architecture type.
    **Constraints**
    N/A
    **Range**
    - **X86**: complex instruction set compute.
    - **ARM**: simplified instruction set compute.
    **Default Value**
    N/A
  --bss_param.charging_mode
    optional    string    body    **Definition**
    Billing mode. This parameter specifies a payment mode.
    **Constraints**
    N/A
    **Range**
    - **prePaid**: indicates the yearly/monthly billing mode.
    - **postPaid**: pay-per-use billing.
    **Default Value**
    postPaid
  --bss_param.is_auto_pay
    optional    boolean    body    **Definition**
    Whether the order is automatically or manually paid.
    **Constraints**
    N/A
    **Range**
    - **true**: yes. The order will be automatically paid.
    - **false**: The order must be manually paid.
    **Default Value**
    N/A
  --bss_param.is_auto_renew
    optional    boolean    body    **Definition**
    Indicates whether auto-renewal is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Subscriptions will be automatically renewed.
    - **false**: Subscriptions will not be automatically renewed.
    **Default Value**
    false
  --bss_param.order_id
    optional    string    body    **Definition**
    This parameter can be used to specify an order number for creating a yearly/monthly instance. It is obtained from CBC. If this parameter is not specified, an order ID is automatically created.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --bss_param.period_num
    optional    integer    body    **Definition**
    Number of subscription periods.
    **Constraints**
    This parameter is valid and mandatory only when **chargingMode** is set to **prePaid**.
    **Range**
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value ranges from **1** to **3**.
    **Default Value**
    N/A
  --bss_param.period_type
    optional    string    body    **Definition**
    Subscription type.
    **Constraints**
    This parameter is valid and mandatory only when **chargingMode** is set to **prePaid**.
    **Range**
    - **month**: monthly subscription
    - **year**: yearly subscription
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description of an instance.
    **Constraints**
    0–1024 characters. [Do not use angle brackets (><) or start with the following characters in full-width or half-width forms: =+-@](tag:hcs)
    
    The backslash (\\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\\) before the characters, for example, **\\\\\** and **\\\"**.
    **Range**
    N/A
    **Default Value**
    N/A
  --disk_encrypted_enable
    optional    boolean    body    **Definition**
    Whether to enable disk encryption.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --disk_encrypted_key
    optional    string    body    **Definition**
    Disk encryption key. The value is blank when disk encryption is disabled.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enable_acl
    optional    boolean    body    **Definition**
    Whether to enable access control.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enable_publicip
    optional    boolean    body    **Definition**
    Whether to enable public access. By default, public access is disabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID. This parameter is mandatory for an enterprise project account.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ipv6_broker_address
    optional    string    body    **Definition**
    IPv6 address of the service data.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ipv6_enable
    optional    boolean    body    **Definition**
    Whether IPv6 is supported. [Huawei Cloud Stack does not support this parameter.](tag:hcs,hcs_oemout)
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --ipv6_namesrv_address
    optional    string    body    **Definition**
    IPv6 address of the metadata.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_enable
    optional    boolean    body    **Definition**
    Whether to enable the proxy function.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --publicip_id
    optional    string    body    **Definition**
    ID of the EIP bound to the instance.
    **Constraints**
    Use commas (,) to separate multiple EIP IDs.
    
    This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
    **Range**
    N/A
    **Default Value**
    N/A
  --ssl_enable
    optional    boolean    body    **Definition**
    Whether to enable SSL-encrypted access.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --tls_mode
    optional    string    body    **Definition**
    Security protocol used by an instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ CreateInstanceByEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ CreateInstanceByEngine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "arch_type": "string",
    "available_zones": [
      {}
    ],
    "broker_num": 0,
    "bss_param": {
      "charging_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "order_id": "string",
      "period_num": 0,
      "period_type": "month"
    },
    "description": "string",
    "disk_encrypted_enable": true,
    "disk_encrypted_key": "string",
    "enable_acl": true,
    "enable_publicip": true,
    "engine": "string",
    "engine_version": "string",
    "enterprise_project_id": "string",
    "ipv6_broker_address": "string",
    "ipv6_enable": true,
    "ipv6_namesrv_address": "string",
    "name": "string",
    "product_id": "string",
    "proxy_enable": true,
    "publicip_id": "string",
    "security_group_id": "string",
    "ssl_enable": true,
    "storage_space": 0,
    "storage_spec_code": "string",
    "subnet_id": "string",
    "tls_mode": "string",
    "vpc_id": "string"
  },
  "path": {
    "engine": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ CreateInstanceByEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**
    Instance ID.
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
  "instance_id": "8959ab1c-7n1a-yyb1-a05t-93dfc361b32d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
