# ListInstances

This API is used to query the instances of an account by the specified conditions.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    query    **Definition**:
    Message engine.
    **Constraints**:
    N/A
    **Range**:
    Kafka
    **Default Value**:
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --exact_match_name
    optional    string    query    **Definition**:
    Whether to search for the instance that precisely matches a specified instance name.
    **Constraints**:
    N/A
    **Range**:
    - **'true'**: Yes
    - **'false'**: No
    
    **Default Value**:
    **'false'**
  --include_failure
    optional    string    query    **Definition**:
    Whether to return the number of instances that fail to be created.
    **Constraints**:
    N/A
    **Range**:
    - **'true'**: Yes
    - **'false'**: No
    
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Maximum number of instances that can be returned in a query.
    **Constraints**:
    N/A
    **Range**:
    1–50
    **Default Value**:
    10.
  --name
    optional    string    query    **Definition**:
    Instance name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    string    query    **Definition**:
    Offset where the query starts.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
  --status
    optional    string    query    **Definition**
    Instance status. For details, see [Instance Status](kafka-api-180514012.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine": "value",
    "enterprise_project_id": "value",
    "exact_match_name": "value",
    "include_failure": "value",
    "instance_id": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].name
    string    **Definition**:
    Instance name.
    **Range**:
    N/A
  instances.[N].engine
    string    **Definition**:
    Engine.
    **Range**:
    kafka
  instances.[N].engine_version
    string    **Definition**
    Kafka version.
    **Range**
    [- **1.1.0**](tag:hws,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,sbc,hk_sbc,cmcc,ax,srg)
    [- **2.3.0**](tag:g42,tm,hk_g42,ctc,hk_tm,dt,cmcc,ocb,hws_ocb)
    - **2.7**
    [- **3.x**](tag:hws,hws_hk,dt,sbc,hk_sbc,hcs,fcs,ctc,tm,hk_tm,hws_eu,ax,cmcc,srg)
  instances.[N].description
    string    **Definition**:
    Instance description.
    **Range**:
    N/A
  instances.[N].specification
    string    **Definition**:
    Instance specification.
    **Range**:
    N/A
  instances.[N].storage_space
    integer    **Definition**
    Message storage space, in GB.
    **Range**
    [- 300–300,000 GB for c6.2u4g.cluster Kafka instances
    - 300–600,000 GB for c6.4u8g.cluster Kafka instances
    - 300–1,500,000 GB for c6.8u16g.cluster Kafka instances
    - 300–1,500,000 GB for c6.12u24g.cluster Kafka instances
    - 300–1,500,000 GB for c6.16u32g.cluster Kafka instances](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax,cmcc,sbc,hk_sbc,srg)
    [- 300–300,000 GB for kafka.2u4g.cluster.small Kafka instances](tag:hws,hws_hk,hws_eu,dt,ax)
    [- 300–300,000 GB for kafka.2u8g.cluster Kafka instances](tag:fcs)
    [- 300–600,000 GB for kafka.4u16g.cluster Kafka instances
    - 300–1,500,000 GB for kafka.8u32g.cluster Kafka instances
    - 300–1,500,000 GB for kafka.16u64g.cluster Kafka instances
    - 300–1,500,000 GB for kafka.32u128g.cluster Kafka instances](tag:hcs,fcs)
  instances.[N].partition_num
    string    **Definition**:
    Number of partitions in a Kafka instance.
    **Range**:
    N/A
  instances.[N].used_storage_space
    integer    **Definition**:
    Used message storage space, in GB.
    **Range**:
    N/A
  instances.[N].dns_enable
    boolean    **Definition**:
    Whether to enable domain name access to an instance.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].connect_address
    string    **Definition**:
    Instance IP address.
    **Range**:
    N/A
  instances.[N].port
    integer    **Definition**:
    Instance port.
    **Range**:
    N/A
  instances.[N].status
    string    **Definition**:
    Status of an instance. For details, see [Instance Status](kafka-api-180514012.xml).
    **Range**:
    N/A
  instances.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Range**:
    N/A
  instances.[N].resource_spec_code
    string    **Definition**:
    Resource specification ID.
    **Range**:
    N/A
  instances.[N].charging_mode
    integer    **Definition**
    Billing mode.
    **Range**
    [- **1** indicates pay-per-use billing
    and - **0** indicates yearly/monthly billing.](tag:hws,hws_hk,ctc,cmcc,ax,hws_eu)[Billing mode, which is reserved.](tag:hws_ocb,ocb)
    [- **1**: pay-per-use](tag:dt,g42,tm,hk_g42,hk_tm,hcs,fcs,sbc,hk_sbc)
  instances.[N].vpc_id
    string    **Definition**:
    VPC ID.
    **Range**:
    N/A
  instances.[N].vpc_name
    string    **Definition**:
    VPC name.
    **Range**:
    N/A
  instances.[N].created_at
    string    **Definition**:
    Time when creation is complete.
    
    The time is in the format of timestamp, that is, the offset milliseconds from 1970-01-01 00:00:00 UTC to the specified time.
    **Range**:
    N/A
  instances.[N].subnet_name
    string    **Definition**:
    Subnet name.
    **Range**:
    N/A
  instances.[N].subnet_cidr
    string    **Definition**:
    Subnet CIDR block.
    **Range**:
    N/A
  instances.[N].user_id
    string    **Definition**:
    User ID.
    **Range**:
    N/A
  instances.[N].user_name
    string    **Definition**:
    Username.
    **Range**:
    N/A
  instances.[N].access_user
    string    **Definition**:
    Username for accessing an instance.
    **Range**:
    N/A
  instances.[N].order_id
    string    **Definition**:
    Indicates an order ID. This parameter has a value only when the billing mode is yearly/monthly mode.
    **Range**:
    N/A
  instances.[N].maintain_begin
    string    **Definition**:
    Time at which the maintenance window starts. The format is *HH:mm:ss*.
    **Range**:
    N/A
  instances.[N].maintain_end
    string    **Definition**:
    Time at which the maintenance window ends. The format is *HH:mm:ss*.
    **Range**:
    N/A
  instances.[N].enable_publicip
    boolean    **Definition**:
    Indicates whether public access is enabled for an instance.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].management_connect_address
    string    **Definition**:
    Indicates the connection address of the Kafka Manager of a Kafka instance.
    **Range**:
    N/A
  instances.[N].ssl_enable
    boolean    **Definition**:
    Whether security authentication is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].broker_ssl_enable
    boolean    **Definition**:
    Indicates whether to enable encrypted replica transmission among brokers.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].kafka_security_protocol
    string    **Definition**
    Security protocol used by Kafka.
    If **port_protocols** is not returned in the instance details, **kafka_security_protocol** works as the security protocol for private and public network access, and cross-VPC access.
    Otherwise, **kafka_security_protocol** works as the security protocol only for cross-VPC access. For the security protocol for private and public network access, see **port_protocols**.
    **Range**
    - **PLAINTEXT**: No SSL certificate is used for encrypted transmission, and username and password authentication is not supported. This mode provides better performance but lower security. Do not use this mode for public access in a production environment.
    - **SASL_SSL**: Data is encrypted with SSL certificates for high-security transmission.
    [- **SASL_PLAINTEXT**: Data is transmitted in plaintext with username and password authentication. This protocol uses the SCRAM-SHA-512 mechanism and delivers high performance.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,hk_tm,dt,ax)
  instances.[N].sasl_enabled_mechanisms.[N]
    array<string>    **Definition**:
    Authentication mechanism used after SASL is enabled.
  instances.[N].ssl_two_way_enable
    boolean    **Definition**
    Whether to enable two-way authentication. [Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    - **true**: Yes
    - **false**: No
  instances.[N].cert_replaced
    boolean    **Definition**
    Whether to enable certificate replacement. [Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    - **true**: Yes
    - **false**: No
  instances.[N].public_management_connect_address
    string    **Definition**
    Address for accessing Kafka Manager over public networks. [Huawei Cloud Stack does not support this parameter.](tag:hcs)
    **Range**
    N/A
  instances.[N].enterprise_project_id
    string    **Definition**:
    Enterprise project ID.
    **Range**:
    N/A
  instances.[N].is_logical_volume
    boolean    **Definition**:
    Distinguishes old instances from new instances during instance capacity expansion.
    **Range**:
    - **true**: New instance, which allows dynamic disk capacity expansion without restarting the instance.
    - **false**: Old instance.
  instances.[N].extend_times
    integer    **Definition**
    Times of scaling up the instance disk.
    **Range**
    N/A
  instances.[N].enable_auto_topic
    boolean    **Definition**
    Whether to enable automatic topic creation.
    **Range**
    - **true**: Yes
    - **false**: No
  instances.[N].type
    string    **Definition**:
    Instance type.
    **Range**:
    - **single**: single-node
    - **cluster**: cluster
  instances.[N].product_id
    string    **Definition**:
    Product ID.
    **Range**:
    N/A
  instances.[N].security_group_id
    string    **Definition**:
    Security group ID.
    **Range**:
    N/A
  instances.[N].security_group_name
    string    **Definition**:
    Security group name.
    **Range**:
    N/A
  instances.[N].subnet_id
    string    **Definition**:
    Subnet ID.
    **Range**:
    N/A
  instances.[N].available_zones.[N]
    array<string>    **Definition**:
    AZ ID.
    **Range**:
    N/A
  instances.[N].available_zone_names.[N]
    array<string>    **Definition**:
    AZ name.
    **Range**:
    N/A
  instances.[N].total_storage_space
    integer    **Definition**:
    Total message storage space, in GB.
    **Range**:
    N/A
  instances.[N].public_connect_address
    string    **Definition**:
    Instance IP address for public access. This parameter is available only when public access is enabled for the instance.
    **Range**:
    N/A
  instances.[N].public_connect_domain_name
    string    **Definition**:
    Instance domain name for public access. This parameter is available only when public access is enabled for the instance.
    **Range**:
    N/A
  instances.[N].storage_resource_id
    string    **Definition**:
    Storage resource ID.
    **Range**:
    N/A
  instances.[N].storage_spec_code
    string    **Definition**:
    I/O specification.
    **Range**:
    N/A
  instances.[N].service_type
    string    **Definition**
    Service type.
    **Range**
    advanced
  instances.[N].storage_type
    string    **Definition**
    Storage type.
    **Range**
    hec
  instances.[N].retention_policy
    string    **Definition**:
    Message retention policy.
    **Range**:
    - **time_base**: The earliest messages are deleted.
    - **produce_reject**: New messages cannot be created.
  instances.[N].kafka_public_status
    string    **Definition**:
    Whether Kafka public access is enabled.
    **Range**:
    - **true**: enabled.
    - **closed**: disabled.
    - **false**: not used.
    - **freezed**: frozen.
    - **actived**: unfrozen.
  instances.[N].public_bandwidth
    integer    **Definition**:
    Public network access bandwidth.
    **Range**:
    N/A
  instances.[N].enable_log_collection
    boolean    **Definition**:
    Whether log collection is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].new_auth_cert
    boolean    **Definition**:
    Indicates whether to enable a new certificate.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].cross_vpc_info
    string    **Definition**:
    Cross-VPC access information.
    **Range**:
    N/A
  instances.[N].public_cross_vpc_info
    string    **Definition**
    Public network cross-VPC access information.
    **Range**
    N/A
  instances.[N].ipv6_enable
    boolean    **Definition**:
    Whether IPv6 is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].ipv6_connect_addresses.[N]
    array<string>    **Definition**:
    IPv6 connection address.
  instances.[N].connector_enable
    boolean    **Definition**:
    Indicates whether dumping is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].connector_node_num
    integer    **Definition**:
    Number of connectors.
    **Range**:
    0–16
  instances.[N].connector_id
    string    **Definition**:
    Dumping task ID.
    **Range**:
    N/A
  instances.[N].rest_enable
    boolean    **Definition**:
    Indicates whether the Kafka REST function is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].rest_connect_address
    string    **Definition**:
    Indicates the Kafka REST connection address.
    **Range**:
    N/A
  instances.[N].public_boundwidth
    integer    **Definition**:
    Public network access bandwidth. To be deleted.
    **Range**:
    N/A
  instances.[N].message_query_inst_enable
    boolean    **Definition**:
    Indicates whether message query is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].vpc_client_plain
    boolean    **Definition**:
    Indicates whether intra-VPC plaintext access is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].support_features
    string    **Definition**:
    Indicates the list of features supported by the Kafka instance.
    **Range**:
    N/A
  instances.[N].trace_enable
    boolean    **Definition**:
    Indicates whether message tracing is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].agent_enable
    boolean    **Definition**:
    Indicates whether the proxy is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].pod_connect_address
    string    **Definition**:
    Indicates the connection address on the tenant side.
    **Range**:
    N/A
  instances.[N].disk_encrypted
    boolean    **Definition**:
    Whether disk encryption is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].disk_encrypted_key
    string    **Definition**:
    Disk encryption key. If disk encryption is not enabled, this parameter is left blank.
    **Range**:
    N/A
  instances.[N].kafka_private_connect_address
    string    **Definition**:
    Indicates the private connection address of a Kafka instance.
    **Range**:
    N/A
  instances.[N].kafka_private_connect_domain_name
    string    **Definition**:
    Indicates the private domain name of a Kafka instance.
    **Range**:
    N/A
  instances.[N].ces_version
    string    **Definition**:
    Cloud Eye version.
    **Range**:
    N/A
  instances.[N].public_access_enabled
    string    **Definition**:
    Time when public access was enabled for an instance.
    **Range**:
    - **true**: already enabled.
    - **actived**: already enabled.
    - **closed**: already disabled.
    - **false**: already disabled.
  instances.[N].node_num
    integer    **Definition**:
    Number of nodes.
    **Range**:
    - [**1**: number of nodes of a single-node Kafka instance.](tag:hws,hws_hk,hws_eu,dt,hcs,ax)
    - 3–50: number of nodes of a cluster Kafka instance.
  instances.[N].port_protocols.private_plain_enable
    boolean    **Definition**:
    Whether private plaintext access is supported by an instance.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].port_protocols.private_plain_address
    string    **Definition**
    Connection addresses of Kafka private plaintext access.
    **Range**
    N/A
  instances.[N].port_protocols.private_plain_domain_name
    string    **Definition**:
    Private plaintext connection domain name.
    **Range**:
    N/A
  instances.[N].port_protocols.private_sasl_ssl_enable
    boolean    **Definition**:
    Whether the instance supports private SASL_SSL access.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].port_protocols.private_sasl_ssl_address
    string    **Definition**
    Connection addresses of the Kafka private SASL_SSL access mode.
    **Range**
    N/A
  instances.[N].port_protocols.private_sasl_ssl_domain_name
    string    **Definition**:
    Private SASL_SSL connection domain name.
    **Range**:
    N/A
  instances.[N].port_protocols.private_sasl_plaintext_enable
    boolean    **Definition**:
    Whether the instance supports private SASL_PLAINTEXT access.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].port_protocols.private_sasl_plaintext_address
    string    **Definition**
    Connection addresses of the Kafka private SASL_PLAINTEXT access mode.
    **Range**
    N/A
  instances.[N].port_protocols.private_sasl_plaintext_domain_name
    string    **Definition**:
    Private SASL_PLAINTEXT connection domain name.
    **Range**:
    N/A
  instances.[N].port_protocols.public_plain_enable
    boolean    **Definition**:
    Whether the instance supports public plaintext access.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].port_protocols.public_plain_address
    string    **Definition**
    Connection addresses of Kafka public plaintext access.
    **Range**
    N/A
  instances.[N].port_protocols.public_plain_domain_name
    string    **Definition**:
    Public plaintext connection domain name.
    **Range**:
    N/A
  instances.[N].port_protocols.public_sasl_ssl_enable
    boolean    **Definition**:
    Whether the instance supports public SASL_SSL access.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].port_protocols.public_sasl_ssl_address
    string    **Definition**
    Connection addresses of the Kafka public SASL_SSL access mode.
    **Range**
    N/A
  instances.[N].port_protocols.public_sasl_ssl_domain_name
    string    **Definition**:
    Public SASL_SSL connection domain name.
    **Range**:
    N/A
  instances.[N].port_protocols.public_sasl_plaintext_enable
    boolean    **Definition**:
    Whether the instance supports public SASL_PLAINTEXT access.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].port_protocols.public_sasl_plaintext_address
    string    **Definition**
    Connection addresses of the Kafka public SASL_PLAINTEXT access mode.
    **Range**
    N/A
  instances.[N].port_protocols.public_sasl_plaintext_domain_name
    string    **Definition**:
    Public SASL_PLAINTEXT connection domain name.
    **Range**:
    N/A
  instances.[N].enable_acl
    boolean    **Definition**:
    Indicates whether access control is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].new_spec_billing_enable
    boolean    **Definition**:
    Whether billing based on new specifications is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instances.[N].broker_num
    integer    **Definition**:
    Number of nodes.
    **Range**:
    N/A
  instances.[N].tags.[N].key
    string    **Definition**:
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
  instances.[N].tags.[N].value
    string    **Definition**:
    Tag value.
    **Constraints**:
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].dr_enable
    boolean    **Definition**:
    Whether DR is enabled.
    **Range**:
    - **true**: Yes
    - **false**: No
  instance_num
    integer    **Definition**:
    Number of instances.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_num": 0,
  "instances": [
    {
      "access_user": "string",
      "agent_enable": true,
      "available_zone_names": [
        "string"
      ],
      "available_zones": [
        "string"
      ],
      "broker_num": 0,
      "broker_ssl_enable": true,
      "cert_replaced": true,
      "ces_version": "string",
      "charging_mode": 0,
      "connect_address": "string",
      "connector_enable": true,
      "connector_id": "string",
      "connector_node_num": 0,
      "created_at": "string",
      "cross_vpc_info": "string",
      "description": "string",
      "disk_encrypted": true,
      "disk_encrypted_key": "string",
      "dns_enable": true,
      "dr_enable": true,
      "enable_acl": true,
      "enable_auto_topic": true,
      "enable_log_collection": true,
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
      "kafka_private_connect_address": "string",
      "kafka_private_connect_domain_name": "string",
      "kafka_public_status": "string",
      "kafka_security_protocol": "string",
      "maintain_begin": "string",
      "maintain_end": "string",
      "management_connect_address": "string",
      "message_query_inst_enable": true,
      "name": "string",
      "new_auth_cert": true,
      "new_spec_billing_enable": true,
      "node_num": 0,
      "order_id": "string",
      "partition_num": "string",
      "pod_connect_address": "string",
      "port": 0,
      "port_protocols": {
        "private_plain_address": "string",
        "private_plain_domain_name": "string",
        "private_plain_enable": true,
        "private_sasl_plaintext_address": "string",
        "private_sasl_plaintext_domain_name": "string",
        "private_sasl_plaintext_enable": true,
        "private_sasl_ssl_address": "string",
        "private_sasl_ssl_domain_name": "string",
        "private_sasl_ssl_enable": true,
        "public_plain_address": "string",
        "public_plain_domain_name": "string",
        "public_plain_enable": true,
        "public_sasl_plaintext_address": "string",
        "public_sasl_plaintext_domain_name": "string",
        "public_sasl_plaintext_enable": true,
        "public_sasl_ssl_address": "string",
        "public_sasl_ssl_domain_name": "string",
        "public_sasl_ssl_enable": true
      },
      "product_id": "string",
      "public_access_enabled": "string",
      "public_bandwidth": 0,
      "public_boundwidth": 0,
      "public_connect_address": "string",
      "public_connect_domain_name": "string",
      "public_cross_vpc_info": "string",
      "public_management_connect_address": "string",
      "resource_spec_code": "string",
      "rest_connect_address": "string",
      "rest_enable": true,
      "retention_policy": "time_base",
      "sasl_enabled_mechanisms": [
        "PLAIN"
      ],
      "security_group_id": "string",
      "security_group_name": "string",
      "service_type": "string",
      "specification": "string",
      "ssl_enable": true,
      "ssl_two_way_enable": true,
      "status": "string",
      "storage_resource_id": "string",
      "storage_space": 0,
      "storage_spec_code": "string",
      "storage_type": "string",
      "subnet_cidr": "string",
      "subnet_id": "string",
      "subnet_name": "string",
      "support_features": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "total_storage_space": 0,
      "trace_enable": true,
      "type": "single",
      "used_storage_space": 0,
      "user_id": "string",
      "user_name": "string",
      "vpc_client_plain": true,
      "vpc_id": "string",
      "vpc_name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
