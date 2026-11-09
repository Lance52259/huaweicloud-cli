# CreateInstanceByEngine

This API is used to create an instance.

[Pay-per-use and yearly/monthly billing modes are available.](tag:hws,hws_eu,hws_hk,ctc)

- Service: Kafka (Kafka)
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
    required    string    path    Message engine.
  --available_zones.[N]
    required    array<string>    body    AZ ID.
  --broker_num
    required    integer    body    **Definition**:
    Number of brokers.
    **Constraints**:
    N/A
    **Range**:
    [- For kafka.2u4g.cluster.small instances, the number range is 3–30.](tag:hws,hws_hk,hws_eu,dt,ax)
    - For kafka.2u4g.cluster instances, the number range is 3–30.
    - For kafka.4u8g.cluster instances, the number range is 3–30.
    - For kafka.8u16g.cluster instances, the number range is 3–50.
    - For kafka.12u24g.cluster instances, the number range is 3–50.
    - For kafka.16u32g.cluster instances, the number range is 3–50.
    **Default Value**:
    N/A
  --engine
    required    string    body    **Definition**:
    Message engine.
    **Constraints**:
    N/A
    **Range**:
    kafka
    **Default Value**:
    N/A
  --engine_version
    required    string    body    **Definition**
    Message engine version.
    **Constraints**
    N/A
    **Range**
    [- **1.1.0**](tag:hws,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,sbc,hk_sbc,cmcc,ax,srg)
    [- **2.3.0**](tag:g42,tm,hk_g42,ctc,hk_tm,dt,cmcc,ocb,hws_ocb)
    - **2.7**
    [- **3.x**](tag:hws,hws_hk,dt,sbc,hk_sbc,hcs,fcs,ctc,tm,hk_tm,hws_eu,ax,cmcc,srg)
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**:
    Instance name.
    **Constraints**:
    A username must start with a letter. It can contain 4 to 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --product_id
    required    string    body    **Definition**:
    Product ID. Obtain the product ID from [Querying Product Specifications List](ListEngineProducts.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --security_group_id
    required    string    body    **Definition**
    Security group to which the instance belongs. To obtain the security group ID, call the API for querying the security group list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --storage_space
    required    integer    body    **Definition**
    Message storage space, in GB.
    **Constraints**
    The disk capacity can only be set to an integer multiple of 100.
    **Range**
    [- 300–300,000 GB for c6.2u4g.cluster Kafka instances
    - 300–600,000 GB for c6.4u8g.cluster Kafka instances
    - 300–1,500,000 GB for c6.8u16g.cluster Kafka instances
    - 300–1,500,000 GB for c6.12u24g.cluster Kafka instances
    - 300–1,500,000 GB for c6.16u32g.cluster Kafka instances](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,cmcc,sbc,hk_sbc,srg)
    [- 300–300,000 GB for s6.2u4g.cluster.small Kafka instances](tag:hws,hws_hk,hws_eu,dt,ax)
    [- 300–300,000 GB for kafka.2u8g.cluster Kafka instances](tag:fcs)
    [- 300–600,000 GB for kafka.4u16g.cluster Kafka instances
    - 300–1,500,000 GB for kafka.8u32g.cluster Kafka instances
    - 300–1,500,000 GB for kafka.16u64g.cluster Kafka instances
    - 300–1,500,000 GB for kafka.32u128g.cluster Kafka instances](tag:hcs,fcs)
    **Default Value**
    N/A
  --storage_spec_code
    required    string    body    **Definition**
    EVS disk type. [For details about how to select a disk type, see "Disk Types and Performance" in [[Elastic Volume Service Service Overview](https://support.huaweicloud.com/productdesc-evs/en-us_topic_0014580744.html)](tag:hws)[[Elastic Volume Service Service Overview](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html)](tag:hws_hk)[[Elastic Volume Service Service Overview](https://support.huaweicloud.com/eu/productdesc-evs/en-us_topic_0014580744.html)](tag:hws_eu)[*Elastic Volume Service Service Overview*](tag:cmcc)[*Elastic Volume Service User Guide*](tag:dt,g42,hk_g42,ctc,tm,hk_tm,sbc,ocb,hws_ocb,ax,hk_sbc,srg).](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,cmcc,sbc,hk_sbc,srg)
    **Constraints**
    N/A
    **Range**
    - **dms.physical.storage.high.v2**: high I/O EVS
    - **dms.physical.storage.ultra.v2**: ultra-high I/O EVS
    - [**dms.physical.storage.general**: general-purpose SSD EVS](tag:hws,hws_hk,dt,ax)
    - [**dms.physical.storage.extreme**: extreme SSD EVS](tag:hws,hws_hk,dt,ax)
    **Default Value**
    N/A
  --subnet_id
    required    string    body    **Definition**
    Subnet information. To obtain the subnet ID, call the API for querying the subnet list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_subnet01_0003.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --vpc_id
    required    string    body    **Definition**
    VPC ID. To obtain the VPC ID, call the API for querying the VPC list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0003.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0003.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --access_user
    optional    string    body    **Definition**:
    Authentication username.
    **Constraints**:
    Starts with a letter, consists of 4 to 64 characters, and contains only letters, digits, hyphens (-), and underscores (_). This parameter is mandatory when **ssl_enable** is set to **true**. This parameter is invalid when **ssl_enable** is set to **false**.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --arch_type
    optional    string    body    **Definition**
    CPU architecture.
    **Constraints**
    N/A
    **Range**
    - **X86**
    [- **ARM**](tag:hcs,fcs,ctc)
    **Default Value**
    N/A
  --bss_param.charging_mode
    optional    string    body    **Definition**:
    Billing mode.
    **Constraints**:
    N/A
    **Range**:
    - **prePaid**: indicates the yearly/monthly billing mode.
    - **postPaid**: pay-per-use billing.
    **Default Value**:
    postPaid
  --bss_param.is_auto_pay
    optional    boolean    body    **Definition**:
    Whether the order is automatically or manually paid.
    **Constraints**:
    N/A
    **Range**:
    - **true**: yes. The order will be automatically paid.
    - **false**: The order must be manually paid.
    **Default Value**:
    false
  --bss_param.is_auto_renew
    optional    boolean    body    **Definition**:
    Indicates whether auto-renewal is enabled.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Subscriptions will be automatically renewed.
    - **false**: Subscriptions will not be automatically renewed.
    **Default Value**:
    false
  --bss_param.order_id
    optional    string    body    **Definition**:
    This parameter can be used to specify an order number for creating a yearly/monthly instance. It is obtained from CBC.
    
    If this parameter is not specified, an order ID is automatically created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    false
  --bss_param.period_num
    optional    integer    body    **Definition**:
    Number of subscription periods.
    **Constraints**:
    This parameter is valid and mandatory only when **chargingMode** is set to **prePaid**.
    **Range**:
    - If **periodType** is **month**, the value ranges from **1** to **9**.
    - If **periodType** is **year**, the value ranges from **1** to **3**.
    **Default Value**:
    N/A
  --bss_param.period_type
    optional    string    body    **Definition**:
    Subscription period type.
    **Constraints**:
    This parameter is valid and mandatory only when **chargingMode** is set to **prePaid**.
    **Range**:
    - **month**: monthly subscription
    - **year**: yearly subscription
    **Default Value**:
    N/A
  --connector_enable
    optional    boolean    body    **Definition**
    Whether to enable Smart Connect. Smart Connect synchronizes data between Kafka and other cloud services or between two Kafka instances for backup or migration.
    **Constraints**
    [N/A](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --description
    optional    string    body    **Definition**:
    Description of an instance.
    **Constraints**:
    0–1,024 characters [Do not use angle brackets (><) or start with the following characters in full-width or half-width forms: =+-@](tag:hcs,fcs)
    The backslash (\\\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\\\) before the characters, for example, **\\\\** and **\\"**.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --disk_encrypted_enable
    optional    boolean    body    **Definition**:
    Whether disk encryption is enabled.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Yes
    - **false**: No
    **Default Value**:
    false
  --disk_encrypted_key
    optional    string    body    **Definition**:
    Disk encryption key. If disk encryption is not enabled, this parameter is left blank.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --enable_auto_topic
    optional    boolean    body    **Definition**
    Whether to enable automatic Kafka topic creation. Enabling this function automatically creates a topic when a message is produced in or consumed from a topic that does not exist.
    **Constraints**
    [N/A](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --enable_publicip
    optional    boolean    body    **Definition**:
    Whether to enable public access.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Yes
    - **false**: No
    **Default Value**:
    false
  --enterprise_project_id
    optional    string    body    **Definition**:
    Enterprise project ID.
    **Constraints**:
    This parameter is mandatory for an enterprise project account.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --ipv6_enable
    optional    boolean    body    **Definition**
    Whether IPv6 is enabled.
    **Constraints**
    This parameter is valid only when the VPC supports IPv6. [Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --kafka_security_protocol
    optional    string    body    **Definition**
    Security protocol to use after SASL is enabled.
    **Constraints**
    If this parameter is left blank, SASL_SSL authentication is enabled by default. This parameter cannot be manually modified once the instance is created.
    If the **port_protocol** parameter was used in instance creation, its value is used for the private and public network access security protocols and this parameter becomes invalid.
    **Range**
    - **SASL_SSL**: Data is encrypted with SSL certificates for high-security transmission.
    [- **SASL_PLAINTEXT**: Data is transmitted in plaintext with username and password. This protocol delivers better performance.](tag:cmcc,ctc,dt,fcs,g42,hk_g42,sbc,hk_sbc,hws,hws_hk,hws_eu,ax,tm,hk_tm,srg)
    **Default Value**
    N/A
  --maintain_begin
    optional    string    body    **Definition**:
    Start time of the maintenance time window.
    **Constraints**:
    The value is in *HH:mm* format.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --maintain_end
    optional    string    body    **Definition**:
    End time of the maintenance time window.
    **Constraints**:
    The value is in *HH:mm* format.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --password
    optional    string    body    **Definition**:
    Instance password.
    **Constraints**:
    - This parameter is mandatory when **ssl_enable** is set to **true**. This parameter is invalid when **ssl_enable** is set to **false**.
    - Can contain 8 to 32 characters.
    - Must contain at least three of the following character types:
      - Lowercase letters
      - Uppercase letters
      - Digits
      - Special characters include (`~!@#$ %^&*()-_=+\|[{}]:'",<.>/?) and spaces, and cannot start with a hyphen (-).
    
    **Range**:
    N/A
    **Default Value**:
    N/A
  --port_protocol.private_plain_enable
    optional    boolean    body    **Definition**:
    Whether to enable the private plaintext access mode.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Enabled. The connection address is *ip*:9092 and the access protocol is PLAINTEXT.
    - **false**: Disabled.
    **Default Value**:
    false
  --port_protocol.private_sasl_plaintext_enable
    optional    boolean    body    **Definition**
    Whether to enable the private ciphertext access mode using the security protocol SASL_PLAINTEXT.
    **Constraints**
    [**private_sasl_plaintext_enable** and **private_sasl_ssl_enable** cannot be both true.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    - **true**: Yes. The connection address is *ip*:9093 and the access protocol is SASL_PLAINTEXT.
    - **false**: No
    **Default Value**
    false
  --port_protocol.private_sasl_ssl_enable
    optional    boolean    body    **Definition**
    Whether to enable the private ciphertext access mode using the security protocol SASL_SSL.
    **Constraints**
    [**private_sasl_ssl_enable** and **private_sasl_plaintext_enable** cannot be set to true at the same time.](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[N/A](tag:hcs,ocb,hws_ocb)
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --port_protocol.public_plain_enable
    optional    boolean    body    **Definition**:
    Whether to enable the public plaintext access mode.
    **Constraints**:
    Enable public access before enabling public plaintext access.
    **Range**:
    - **true**: Enabled. The connection address is *ip*:9094 and the access protocol is PLAINTEXT.
    - **false**: Disabled.
    **Default Value**:
    false
  --port_protocol.public_sasl_plaintext_enable
    optional    boolean    body    **Definition**
    Whether to enable the public ciphertext access mode using the security protocol SASL_PLAINTEXT.
    **Constraints**
    [**public_sasl_plaintext_enable** and **public_sasl_ssl_enable** cannot be set to true at the same time.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[Huawei Cloud Stack does not support this parameter.](tag:hcs)
    If this parameter is set to true, public access needs to be enabled for the instance.
    **Range**
    - **true**: Yes. The connection address is *ip*:9095 and the access protocol is SASL_PLAINTEXT.
    - **false**: No
    **Default Value**
    false
  --port_protocol.public_sasl_ssl_enable
    optional    boolean    body    **Definition**
    Whether to enable the public ciphertext access using the security protocol SASL_SSL.
    **Constraints**
    [**public_sasl_ssl_enable** and **public_sasl_plaintext_enable** cannot be set to true at the same time.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,sbc,hk_sbc,srg,fcs,cmcc)[N/A](tag:hcs)
    If this parameter is set to true, public access needs to be enabled for the instance.
    **Range**
    - **true**: Yes. The connection address is *ip*:9095 and the access protocol is SASL_SSL.
    - **false**: No
    **Default Value**
    false
  --publicip_id
    optional    string    body    **Definition**
    ID of the EIP bound to the instance. [To obtain the EIP ID, call the API for querying the EIP list by referring to [[Elastic IP API Reference](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[Elastic IP API Reference](https://support.huaweicloud.com/intl/en-us/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[Elastic IP API Reference](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[*Elastic IP API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs).](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    **Constraints**
    Use commas (,) to separate multiple EIP IDs.
    
    This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
    **Range**
    N/A
    **Default Value**
    N/A
  --retention_policy
    optional    string    body    **Definition**:
    Action to be taken when the memory usage reaches the disk capacity threshold.
    **Constraints**:
    N/A
    **Range**:
    - **produce_reject**: New messages cannot be created.
    - **time_base**: The earliest messages are deleted.
    **Default Value**:
    N/A
  --sasl_enabled_mechanisms.[N]
    optional    array<string>    body    **Definition**:
    Authentication mechanism used after SASL is enabled.
    **Constraints**:
    This parameter is mandatory if SASL authentication is enabled (that is, **ssl_enable** is set to **true**). If this parameter is left blank, PLAIN authentication is enabled by default.
  --ssl_enable
    optional    boolean    body    **Definition**:
    Whether SASL is enabled.
    
    [This setting is fixed once the instance is created.](tag:ocb,hws_ocb,hcs)
    **Constraints**:
    N/A
    **Range**:
    - **true**: Yes
    - **false**: No
    **Default Value**:
    N/A
  --tags.[N].key
    optional    string    body    **Definition**:
    Tag key.
    **Constraints**:
    - Cannot be left blank.
    
    - Must be unique for the same instance.
    
    - Can contain 1 to 128 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start with **_sys_**
    
    - Cannot start or end with a space.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --tags.[N].value
    optional    string    body    **Definition**:
    Tag value.
    **Constraints**:
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    **Range**:
    N/A
    **Default Value**:
    N/A
  --tenant_ips.[N]
    optional    array<string>    body    Private IP address.
  --vpc_client_plain
    optional    boolean    body    **Definition**:
    Private plaintext access in a VPC.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka CreateInstanceByEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateInstanceByEngine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_user": "string",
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
    "connector_enable": true,
    "description": "string",
    "disk_encrypted_enable": true,
    "disk_encrypted_key": "string",
    "enable_auto_topic": true,
    "enable_publicip": true,
    "engine": "kafka",
    "engine_version": "string",
    "enterprise_project_id": "string",
    "ipv6_enable": true,
    "kafka_security_protocol": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "name": "string",
    "password": "string",
    "port_protocol": {
      "private_plain_enable": true,
      "private_sasl_plaintext_enable": true,
      "private_sasl_ssl_enable": true,
      "public_plain_enable": true,
      "public_sasl_plaintext_enable": true,
      "public_sasl_ssl_enable": true
    },
    "product_id": "string",
    "publicip_id": "string",
    "retention_policy": "time_base",
    "sasl_enabled_mechanisms": [
      {}
    ],
    "security_group_id": "string",
    "ssl_enable": true,
    "storage_space": 0,
    "storage_spec_code": "dms.physical.storage.high.v2",
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tenant_ips": [
      {}
    ],
    "vpc_client_plain": true,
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
hcloud Kafka CreateInstanceByEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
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
