# CreatePostPaidInstanceByEngine

This API is used to create an instance[ in the pay-per-use[ or yearly/monthly](tag:hws,hws_eu,hws_hk,ctc,cmcc,ax) mode](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,hk_tm,cmcc,sbc,ax,hk_sbc).

- Service: RabbitMQ (RabbitMQ)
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
    required    string    path    **Definition**:
    Message engine.
    **Constraints**:
    N/A
    **Range**:
    **rabbitmq**: RabbitMQ engine.
    **Default Value**:
    N/A
  --access_user
    required    string    body    **Definition**:
    Authentication username.
    **Constraints**:
    Starts with a letter, consists of 4 to 64 characters, and contains only letters, digits, hyphens (-), and underscores (_). This parameter is mandatory when **ssl_enable** is set to **true**. This parameter is invalid when **ssl_enable** is set to **false**.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --available_zones.[N]
    required    array<string>    body    **Definition**:
    AZ ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --engine_version
    required    string    body    **Definition**
    Version of the message engine.
    **Constraints**
    N/A
    **Range**
    [- **3.8.35**](tag:hws,hws_hk,hws_eu,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,srg)
    [- **3.12.13**](tag:srg)
    [- **3.13.7**](tag:dt)
    [- **AMQP-0-9-1**](tag:hws,hws_hk,hws_eu)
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
  --password
    required    string    body    **Definition**:
    Instance password.
    **Constraints**:
    - Can contain 8 to 32 characters.
    - Must contain at least three of the following character types:
      - Lowercase letters
      - Uppercase letters
      - Digits
      - Special characters include (`~!@#$ %^&*()-_=+\|[{}]:'",<.>/?) and spaces, and cannot start with a hyphen (-).
    - This parameter is mandatory when **ssl_enable** is set to **true**. This parameter is invalid when **ssl_enable** is set to **false**.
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
    Security group to which the instance belongs. To obtain the security group ID, call the API for querying the security group list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0011.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0011.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0011.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt).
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
    The disk capacity can be only set to an integer multiple of 100.
    **Range**
    - Single-node instance: 100 GB to 30,000 GB
    
    - Cluster instance: 100 GB × Number of nodes to 30,000 GB × Number of nodes
    **Default Value**
    N/A
  --storage_spec_code
    required    string    body    **Definition**
    Storage I/O specification.
    
    [For details, see [Disk Types and Disk Performance](https://support.huaweicloud.com/productdesc-evs/en-us_topic_0014580744.html).](tag:hws)
    [For details, see [Disk Types and Disk Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).](tag:hws_hk)
    [For details, see [Disk Types and Disk Performance](https://support.huaweicloud.com/eu/productdesc-evs/en-us_topic_0014580744.html).](tag:hws_eu)
    **Constraints**
    N/A
    **Range**
    - **dms.physical.storage.high.v2**: high I/O EVS
    - **dms.physical.storage.ultra.v2**: ultra-high I/O EVS
    [- **dms.physical.storage.general**: general-purpose SSD EVS.](tag:hws,hws_hk,dt,ax)
    [- **dms.physical.storage.extreme**: extreme SSD EVS.](tag:hws,hws_hk,dt,ax)
    **Default Value**
    N/A
  --subnet_id
    required    string    body    **Definition**
    Subnet information. To obtain the subnet ID, call the API for querying the subnet list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0003.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_subnet01_0003.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --vpc_id
    required    string    body    **Definition**
    VPC ID. To obtain the VPC ID, call the API for querying the VPC list by referring to [[Virtual Private Cloud API Reference](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)](tag:hws)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_apiv3_0003.html)](tag:hws_hk)[[Virtual Private Cloud API Reference](https://support.huaweicloud.com/eu/api-vpc/vpc_apiv3_0003.html)](tag:hws_eu)[*Virtual Private Cloud API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --arch_type
    optional    string    body    **Definition**
    CPU architecture.
    **Constraints**
    N/A
    **Range**
    - **X86**: x86 architecture
    [- **ARM**: Kunpeng architecture](tag:hws_test,cmcc,ctc)
    **Default Value**
    N/A
  --broker_num
    optional    integer    body    **Definition**:
    Number of brokers.
    **Constraints**:
    If the product is of the single-node type, there can be only 1 broker. If the product is of the cluster type, there can be 3, 5, or 7 brokers.
    **Range**:
    - **1**
    - **3**
    - **5**
    - **7**
    **Default Value**:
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
  --description
    optional    string    body    **Definition**:
    Description of an instance.
    **Constraints**:
    0–1,024 characters [Do not use angle brackets (><) or start with the following characters in full-width or half-width forms: =+-@](tag:hcs,fcs)
    
    The backslash (\\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\\) before the characters, for example, **\\\\** and **\\"**.
    
    **Range**:
    N/A
    **Default Value**:
    N/A
  --disk_encrypted_enable
    optional    boolean    body    **Definition**
    Whether disk encryption is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    false
  --disk_encrypted_key
    optional    string    body    **Definition**
    Disk encryption key. If disk encryption is not enabled, this parameter is left blank.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enable_acl
    optional    boolean    body    **Definition**:
    ACL
    **Constraints**:
    Available only for the AMQP version.
    **Range**:
    - **true**: enabled.
    - **false**: disabled.
    **Default Value**:
    N/A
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
  --engine
    optional    string    body    **Definition**:
    Message engine.
    **Constraints**:
    N/A
    **Range**:
    **rabbitmq**: RabbitMQ engine.
    **Default Value**:
    N/A
  --enterprise_project_id
    optional    string    body    **Definition**:
    Enterprise project ID.
    **Constraints**:
    This parameter is mandatory for an enterprise project account.
    **Range**:
    N/A
    **Default Value**:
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
  --publicip_id
    optional    string    body    **Definition**
    ID of the EIP bound to the instance. To obtain the EIP ID, call the API for querying the EIP list by referring to [[Elastic IP API Reference](https://support.huaweicloud.com/api-eip/ListPublicipsV3.html)](tag:hws)[[Elastic IP API Reference](https://support.huaweicloud.com/intl/en-us/api-eip/ListPublicipsV3.html)](tag:hws_hk)[[Elastic IP API Reference](https://support.huaweicloud.com/eu/api-eip/ListPublicipsV3.html)](tag:hws_eu)[*Elastic IP API Reference*](tag:ax,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,srg,dt).
    **Constraints**
    Use commas (,) to separate multiple EIP IDs.
    
    This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
    **Range**
    N/A
    **Default Value**
    N/A
  --ssl_enable
    optional    boolean    body    **Definition**:
    Whether to enable SSL.
    **Constraints**:
    N/A
    **Range**:
    - **true**: Yes
    - **false**: No
    **Default Value**:
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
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
  --tags.[N].value
    optional    string    body    **Definition**
    Tag value.
    **Constraints**
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ CreatePostPaidInstanceByEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ CreatePostPaidInstanceByEngine --skeleton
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
    "broker_num": 1,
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
    "engine": "rabbitmq",
    "engine_version": "string",
    "enterprise_project_id": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "name": "string",
    "password": "string",
    "product_id": "string",
    "publicip_id": "string",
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
hcloud RabbitMQ CreatePostPaidInstanceByEngine --cli-profile=profileName --cli-jsonInput=request.json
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
