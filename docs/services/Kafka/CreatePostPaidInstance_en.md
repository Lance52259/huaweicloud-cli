# CreatePostPaidInstance

This API is used to create pay-per-use Kafka instances.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --available_zones.[N]
    required    array<string>    body    AZ ID.
  --engine
    required    string    body    Message engine. Value: **kafka**.
  --engine_version
    required    string    body    Message engine version. Values:
      [- **1.1.0**](tag:hws,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,sbc,hk_sbc,cmcc,ax,srg)
      [- **2.3.0**](tag:g42,tm,hk_g42,ctc,hk_tm,dt,cmcc,ocb,hws_ocb)
      - **2.7**
      [- **3.x**](tag:hws,hws_hk,dt,sbc,hk_sbc,hcs,fcs,ctc,tm,hk_tm,hws_eu,ax,cmcc,srg)
  --name
    required    string    body    Instance name.
    
    An instance name starts with a letter, consists of 4 to 64 characters, and can contain only letters, digits, underscores (_), and hyphens (-).
  --product_id
    required    string    body    Product ID.Obtain the product ID from [Querying Product Specifications List](ListEngineProducts.xml).[Specifications available for creating a Kafka instance:(product_id/specification/partition_num/storage_space)00300-30308-0--0/100MB/300/600;00300-30310-0--0/300MB/900/1200;00300-30312-0--0/600MB/1800/2400;00300-30314-0--0/1200MB/1800/4800](tag:dt)
  --security_group_id
    required    string    body    Security group to which the instance belongs.
    
    To obtain the security group ID, call the API for querying the security group list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs).
  --storage_space
    required    integer    body    Message storage space in GB. Note that the disk capacity can only be set to an integer multiple of 100. Range:
      - 600–90,000 GB for 100 MB/s Kafka instances
      - 1,200–90,000 GB for 300 MB/s Kafka instances
      - 2,400–90,000 GB for 600 MB/s Kafka instances
      - 4,800–90,000 GB for 1200 MB/s Kafka instances
      [- 300–300,000 GB for c6.2u4g.cluster Kafka instances
      - 300–600,000 GB for c6.4u8g.cluster Kafka instances
      - 300–900,000 GB for c6.8u16g.cluster Kafka instances
      - 300–900,000 GB for c6.12u24g.cluster Kafka instances
      - 300–900,000 GB for c6.16u32g.cluster Kafka instances](tag:hws,hws_hk)
  --storage_spec_code
    required    string    body    Storage I/O flavor.
    [The storage I/O specifications of the old and new specifications are different. Select the corresponding storage I/O specifications when creating an instance.
    Value range for new specifications:
      - **dms.physical.storage.high.v2**: high I/O
      - **dms.physical.storage.ultra.v2**: ultra-high I/O
    
    Value range for old specifications:](tag:hws,hk)
      - **dms.physical.storage.high** or **dms.physical.storage.ultra** when the parameter **specification** is **100MB** or **300MB**
      - **dms.physical.storage.ultra** when the parameter **specification** is **600MB** or **1200MB**
    
    For details about how to select a disk type, see [[Elastic Volume Service Service Overview](https://support.huaweicloud.com/productdesc-evs/en-us_topic_0014580744.html)](tag:hws)[[Elastic Volume Service Service Overview](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html)](tag:hws_hk)[[Elastic Volume Service Service Overview](https://support.huaweicloud.com/eu/productdesc-evs/en-us_topic_0014580744.html)](tag:hws_eu)[*Service Overview*](tag:cmcc)["Disk Types and Performance" in [*Elastic Volume Service User Guide*](tag:dt,g42,hk_g42,ctc,tm,hk_tm,sbc,ocb,hws_ocb,ax,hk_sbc,srg).
  --subnet_id
    required    string    body    Subnet information.
    
    To obtain the subnet ID, call the API for querying the subnet list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_subnet01_0003.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs).
  --vpc_id
    required    string    body    VPC ID.
    
    To obtain the VPC ID, call the API for querying the VPC list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0003.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0003.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt,ocb,hws_ocb,hcs,fcs).
  --access_user
    optional    string    body    This parameter is mandatory when **ssl_enable** is set to **true**. This parameter is invalid when **ssl_enable** is set to **false**.
    
    The username must be 4 to 64 characters long and can contain only letters, digits, and hyphens (-).
  --broker_num
    optional    integer    body    Number of brokers.
    Value range:
     - You do not need to set this parameter if the instance uses old specifications.
     - If the instance uses new specifications, the value range is 3–50.
  --connector_enable
    optional    boolean    body    Whether to enable message dumping. [Huawei Cloud Stack does not support this parameter.](tag:hcs)
    By default, message dumping is disabled.
  --description
    optional    string    body    Description of an instance.
    
    The description supports up to 1024 characters. [Do not use angle brackets (><) or start with the following characters in full-width or half-width forms: =+-@](tag:hcs,fcs)
    
    > The backslash (\\\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\\\) before the characters, for example, **\\** and **\"**.
  --disk_encrypted_enable
    optional    boolean    body    Indicates whether disk encryption is enabled.
  --disk_encrypted_key
    optional    string    body    Disk encryption key. If disk encryption is not enabled, this parameter is left blank.
  --enable_auto_topic
    optional    boolean    body    Indicates whether to enable automatic topic creation.
    - **true**: yes
    - **false**: no
    
    If automatic topic creation is enabled, a topic will be automatically created with 3 partitions and 3 replicas when a message is produced to or consumed from a topic that does not exist.
    
    The default value is **false**.
  --enable_publicip
    optional    boolean    body    Whether to enable public access. By default, public access is disabled.
    - **true**: enable
    - **false**: disable
  --enterprise_project_id
    optional    string    body    Enterprise project ID. This parameter is mandatory for an enterprise project account.
  --kafka_security_protocol
    optional    string    body    **Definition**
    Security protocol to use after SASL is enabled.
    **Constraints**
    - If this parameter is left blank, SASL_SSL authentication is enabled by default. This parameter cannot be manually modified once the instance is created.
    - If the **port_protocol** parameter was used in instance creation, its value is used for the private and public network access security protocols and this parameter becomes invalid.
    **Range**
    - **SASL_SSL**: Data is encrypted with SSL certificates for high-security transmission.
    [- **SASL_PLAINTEXT**: Data is transmitted in plaintext with username and password. This protocol delivers better performance.](tag:cmcc,ctc,dt,fcs,g42,hk_g42,sbc,hk_sbc,hws,hws_hk,hws_eu,ax,tm,hk_tm,srg)
    **Default Value**
    N/A
  --maintain_begin
    optional    string    body    Time at which the maintenance window starts. The format is HH:mm.
  --maintain_end
    optional    string    body    Time at which the maintenance window ends. The format is HH:mm.
  --partition_num
    optional    integer    body    Maximum number of partitions in a Kafka instance.
      - The value is **300** when **specification** is **100MB**.
      - The value is **900** when **specification** is **300MB**.
      - The value is **1800** when **specification** is **600MB**.
      - The value is **1800** when **specification** is **1200MB**.
    
    [You do not need to set this parameter if the instance uses new specifications. For details about the maximum number of partitions for each specification, see https://support.huaweicloud.com/en-us/productdesc-kafka/Kafka-specification.html.](tag:hws)
    [You do not need to set this parameter if the instance uses new specifications. For details about the maximum number of partitions for each specification, see https://support.huaweicloud.com/intl/en-us/productdesc-kafka/Kafka-specification.html.](tag:hws_hk)
  --password
    optional    string    body    This parameter is mandatory when **ssl_enable** is set to **true**. This parameter is invalid when **ssl_enable** is set to **false**.
    
    Instance password.
    
    The password must meet the following complexity requirements:
    - Can contain 8 to 32 characters.
    - Must contain at least three of the following character types:
      - Lowercase letters
      - Uppercase letters
      - Digits
      - Special characters include (`~!@#$ %^&*()-_=+\|[{}]:'",<.>/?) and spaces, and cannot start with a hyphen (-).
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
  --public_bandwidth
    optional    integer    body    Public network bandwidth. Unit: Mbit/s
    
    
    [Range:
    
    
    - When **specification** is **100MB**, the value must be a multiple of the number of brokers and fall in the range from 3 to 900.
    
    
    - When **specification** is **300MB**, the value must be a multiple of the number of brokers and fall in the range from 3 to 900.
    
    
    - When **specification** is **600MB**, the value must be a multiple of the number of brokers and fall in the range from 4 to 1200.
    
    
    - When **specification** is **1200MB**, the value must be a multiple of the number of brokers and fall in the range from 8 to 2400.](tag:hws,hws_hk,dt,ocb,hws_ocb,ctc,sbc,hk_sbc,cmcc,g42,tm,hk_g42,hk_tm)
    
    
    
    [Range for old specifications:
    
    
    - When **specification** is **100MB**, the value must be a multiple of the number of brokers and fall in the range from 3 to 900.
    
    
    - When **specification** is **300MB**, the value must be a multiple of the number of brokers and fall in the range from 3 to 900.
    
    
    - When **specification** is **600MB**, the value must be a multiple of the number of brokers and fall in the range from 4 to 1200.
    
    
    - When **specification** is **1200MB**, the value must be a multiple of the number of brokers and fall in the range from 8 to 2400.
    
    
    
    Range for new specifications:
    
    
    - When **specification** is **c6.2u4g.cluster**, the value must be a multiple of the number of brokers and fall in the range from 3 to 250.
    
    
    - When **specification** is **c6.4u8g.cluster**, the value must be a multiple of the number of brokers and fall in the range from 3 to 500.
    
    
    - When **specification** is **c6.8u16g.cluster**, the value must be a multiple of the number of brokers and fall in the range from 4 to 1000.
    
    
    - When **specification** is **c6.12u24g.cluster**, the value must be a multiple of the number of brokers and fall in the range from 8 to 1500.
    
    
    -
    
    When **specification** is **c6.16u32g.cluster**, the value must be a multiple of the number of brokers and fall in the range from 8 to 2000.](tag:hws,hws_hk)
  --publicip_id
    optional    string    body    ID of the EIP bound to the instance. [To obtain the EIP ID, call the API for querying the EIP list by referring to [[Elastic IP API Reference](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[Elastic IP API Reference](https://support.huaweicloud.com/intl/en-us/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[Elastic IP API Reference](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[*Elastic IP API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs).](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,srg,dt,ocb,hws_ocb,hcs,fcs,hws,hws_hk,hws_eu)
    
    Use commas (,) to separate multiple EIP IDs.
    
    This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
  --retention_policy
    optional    string    body    Action to be taken when the memory usage reaches the disk capacity threshold.
    
    The value can be:
    - **produce_reject**: New messages cannot be created.
    - **time_base**: The earliest messages are deleted.
  --sasl_enabled_mechanisms.[N]
    optional    array<string>    body    Authentication mechanism to use after SASL is enabled. This parameter is mandatory if SASL authentication is enabled (ssl_enable=true).
    
    If this parameter is left blank, PLAIN authentication is enabled by default.
    
    Select both or either of the following mechanisms for SASL authentication.
    Options:
    - **PLAIN**: simple username and password verification.
    - **SCRAM-SHA-512**: user credential verification, which is more secure than **PLAIN**.
  --specification
    optional    string    body    [For a Kafka instance using new specifications, this parameter indicates the service TPS of the instance. Options:
      - **c6.2u4g.cluster**
      - **c6.4u8g.cluster**
      - **c6.8u16g.cluster**
      - **c6.12u24g.cluster**
      - **c6.16u32g.cluster**
    
    For a Kafka instance using old specifications:](tag:hws,hws_hk)
    This parameter indicates the baseline bandwidth of the instance, that is, the maximum amount of data transferred per unit time. Unit: MB. Values:
      - **100MB**
      - **300MB**
      - **600MB**
      - **1200MB**
    
    Note: The value of this parameter is determined by the product ID (**product_id**) and does not need to set manually.
  --ssl_enable
    optional    boolean    body    Whether to enable SSL encryption for access.
    
    This setting is fixed once the instance is created.
    
    - **true**: enable
    - **false**: disable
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka CreatePostPaidInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreatePostPaidInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_user": "string",
    "available_zones": [
      {}
    ],
    "broker_num": 0,
    "connector_enable": true,
    "description": "string",
    "disk_encrypted_enable": true,
    "disk_encrypted_key": "string",
    "enable_auto_topic": true,
    "enable_publicip": true,
    "engine": "kafka",
    "engine_version": "string",
    "enterprise_project_id": "string",
    "kafka_security_protocol": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "name": "string",
    "partition_num": 250,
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
    "public_bandwidth": 0,
    "publicip_id": "string",
    "retention_policy": "time_base",
    "sasl_enabled_mechanisms": [
      {}
    ],
    "security_group_id": "string",
    "specification": "100MB",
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
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka CreatePostPaidInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID.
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
