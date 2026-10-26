# ListInstances

This API is used to query the instances of an account by the specified conditions.

- Service: RocketMQ (RocketMQ)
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
    required    string    query    **Definition**
    Message engine type.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ engine.
    - **reliability**: RocketMQ engine alias.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
  --exact_match_name
    optional    string    query    **Definition**
    Whether to search for the instance that precisely matches a specified instance name.
    **Constraints**
    N/A
    **Range**
    - **'true'**: yes
    - **'false'**: no
    
    **Default value**
    **'false'**
  --include_failure
    optional    string    query    **Definition**
    Whether to return the number of instances that fail to be created.
    **Constraints**
    N/A
    **Range**
    - **'true'**: yes
    - **'false'**: no
    
    **Default value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of instances that can be returned in a query.
    **Constraints**
    N/A
    **Range**
    1–50
    **Default value**
    10
  --name
    optional    string    query    **Definition**
    Instance name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default value**
    N/A
  --status
    optional    string    query    **Definition**
    Instance status.
    **Constraints**
    N/A
    **Range**
    [For details, see [Instance Status](hrm-api-0010.xml).](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,dt,ax,srg)[ For details, see [Instance Status](kafka-api-180514012.xml).](tag:hcs,fcs)
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListInstances --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].name
    string    **Definition**
    Instance name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].engine
    string    **Definition**
    Message engine.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    N/A
  instances.[N].status
    string    **Definition**
    Status.
    **Constraints**
    N/A
    **Range**
    [For details, see [Instance Status](hrm-api-0010.xml).](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,dt,ax,srg)[ For details, see [Instance Status](kafka-api-180514012.xml).](tag:hcs,fcs)
    **Default Value**
    N/A
  instances.[N].description
    string    **Definition**
    Message description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].type
    string    **Definition**
    Instance type.
    **Constraints**
    N/A
    **Range**
    [- **single**: 4.8.0 single-node.](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **cluster**: 4.8.0 cluster](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **single.basic**: 5.x single-node basic edition](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,hcs,fcs,hcs_oemout,srg)
    [- **cluster.basic**: 5.x cluster basic edition](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,hcs,fcs,hcs_oemout,srg)
    [- **cluster.professional**: 5.x cluster professional edition](tag:hws,hws_eu,hws_hk,ctc,srg)
    **Default Value**
    N/A
  instances.[N].specification
    string    **Definition**
    Instance specification.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].engine_version
    string    **Definition**
    Instance version.
    **Constraints**
    N/A
    **Range**
    [- **4.8.0**](tag:hws,hws_eu,hws_hk,ocb,hws_ocb,ctc,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,cmcc,ax,srg)
    [- **5.x**](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt,hcs,fcs,ax,srg,hcs_oemout)
    **Default Value**
    N/A
  instances.[N].instance_id
    string    **Definition**
    Instance ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].arch_type
    string    **Definition**
    Architecture type.
    **Range**
    - **X86**
    - **ARM**
  instances.[N].charging_mode
    integer    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    [**1** indicates pay-per-use.](tag:hws_eu,g42,hk_g42,tm,sbc,hk_sbc,hk_tm,dt)[**1**: pay-per-use; **0**: yearly/monthly.](tag:hws,hws_eu,hws_hk,ctc,cmcc,ax)[Billing mode. This parameter is not used.](tag:ocb,hws_ocb,hcs,fcs,hcs_oemout,srg)
    **Default Value**
    N/A
  instances.[N].vpc_id
    string    **Definition**
    VPC ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].vpc_name
    string    **Definition**
    VPC name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].created_at
    string    **Definition**
    Time when creation is complete.
    
    The time is in the format of timestamp, that is, the offset milliseconds from 1970-01-01 00:00:00 UTC to the specified time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].product_id
    string    **Definition**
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
  instances.[N].security_group_id
    string    **Definition**
    Security group ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].security_group_name
    string    **Definition**
    Security group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].subnet_id
    string    **Definition**
    Subnet ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].subnet_cidr
    string    **Definition**
    Subnet route.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].available_zones.[N]
    array<string>    **Definition**
    AZ ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].available_zone_names.[N]
    array<string>    **Definition**
    AZ name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].user_id
    string    **Definition**
    User ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].user_name
    string    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].maintain_begin
    string    **Definition**
    Time at which the maintenance window starts. The format is *HH:mm:ss*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].maintain_end
    string    **Definition**
    Time at which the maintenance window ends. The format is *HH:mm:ss*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].enable_log_collection
    boolean    **Definition**
    Whether log collection is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].storage_space
    integer    **Definition**
    Storage space, in GB.
    **Constraints**
    N/A
    **Range**
    Different instance specifications support different storage configurations.
    [- RocketMQ 5.x single-node storage range: 100–30000](tag:dt)
    [- RocketMQ 5.x cluster storage range: 200–60000](tag:dt)
    **Default Value**
    N/A
  instances.[N].used_storage_space
    integer    **Definition**
    Used message storage space, in GB.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].enable_publicip
    boolean    **Definition**
    Whether to enable public access.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].publicip_id
    string    **Definition**
    ID of the EIP bound to the instance.
    
    Use commas (,) to separate multiple EIP IDs.
    
    This parameter is mandatory if public access is enabled (that is, **enable_publicip** is set to **true**).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].publicip_address
    string    **Definition**
    Public IP address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].ssl_enable
    boolean    **Definition**
    Whether SSL is enabled.
    **Range**
    - **true**: yes
    - **false**: no
  instances.[N].cross_vpc_info
    string    **Definition**
    Cross-VPC access information.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].storage_resource_id
    string    **Definition**
    Storage resource ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].storage_spec_code
    string    **Definition**
    Storage specification code.
    **Constraints**
    N/A
    **Range**
    - **dms.physical.storage.high.v2**: high I/O disk
    - **dms.physical.storage.ultra.v2**: ultra-high I/O disk
    [- **dms.physical.storage.general**: general-purpose SSD](tag:hws,hws_hk,dt,ctc,ax)
    [- **dms.physical.storage.extreme**: extreme SSD](tag:hws,hws_hk,dt,ctc,ax)
    **Default Value**
    N/A
  instances.[N].service_type
    string    **Definition**
    Service type.
    **Constraints**
    N/A
    **Range**
    - **advanced**:[ Huawei Cloud service type.](tag:hws,hws_hk)[ Service type.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,dt,hcs_oemout,ax,srg)
    [- **dec**: Dedicated cloud service type.](tag:hws,hws_hk)
    **Default Value**
    N/A
  instances.[N].storage_type
    string    **Definition**
    Storage type.
    **Constraints**
    N/A
    **Range**
    - **hec**:[ Huawei Cloud storage type.](tag:hws,hws_hk)[ Storage type.](tag:ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,hcs,fcs,dt,hcs_oemout,ax,srg)
    [- **dss**: Dedicated cloud storage type.](tag:hws,hws_hk)
    **Default Value**
    N/A
  instances.[N].extend_times
    integer    **Definition**
    Extension time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].ipv6_enable
    boolean    **Definition**
    Whether IPv6 is enabled. [Huawei Cloud Stack does not support this parameter.](tag:hcs,hcs_oemout)
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].support_features
    string    **Definition**
    Features supported by the instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].disk_encrypted
    boolean    **Definition**
    Whether disk encryption is enabled.
    **Range**
    - **true**: yes
    - **false**: no
  instances.[N].disk_encrypted_key
    string    **Definition**
    Disk encryption key. If disk encryption is not enabled, this parameter is left blank.
    **Range**
    N/A
  instances.[N].ces_version
    string    **Definition**
    Cloud Eye version.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].node_num
    integer    **Definition**
    Number of nodes. (This field is available only for RocketMQ 4.8.0 instances.)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].new_spec_billing_enable
    boolean    **Definition**
    Whether billing based on new specifications is enabled.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].enable_acl
    boolean    **Definition**
    Whether to enable access control.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].broker_num
    integer    **Definition**
    Number of brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].dns_enable
    boolean    **Definition**
    Whether to enable domain name access to an instance.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].namesrv_address
    string    **Definition**
    Metadata address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].namesrv_domain_name
    string    **Definition**
    Metadata domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].broker_address
    string    **Definition**
    Service data address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].ipv6_broker_address
    string    **Definition**
    IPv6 address of the service data.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].public_namesrv_address
    string    **Definition**
    Public network metadata address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].ipv6_namesrv_address
    string    **Definition**
    IPv6 address of the metadata.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].public_namesrv_domain_name
    string    **Definition**
    Public metadata domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].public_broker_address
    string    **Definition**
    Public network service data address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].grpc_address
    string    **Definition**
    gRPC connection address (displayed only for RocketMQ 5.x).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].grpc_domain_name
    string    **Definition**
    gRPC connection domain name (displayed only for RocketMQ 5.x).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].public_grpc_address
    string    **Definition**
    Public gRPC connection address (displayed only for RocketMQ 5.x).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].public_grpc_domain_name
    string    **Definition**
    Public gRPC domain name (displayed only for RocketMQ 5.x).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].tags.[N].key
    string    Tag key.
    
    - Must be specified.
    
    - Must be unique for the same instance.
    
    - Can contain 1 to 128 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start or end with a space.
  instances.[N].tags.[N].value
    string    Tag value.
    
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start or end with a space.
  instances.[N].total_storage_space
    integer    **Definition**
    Total storage space.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].resource_spec_code
    string    **Definition**
    Resource specification.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].produce_portion
    integer    **Definition**
    Production TPS proportion.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].consume_portion
    integer    **Definition**
    Consumption TPS proportion.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].dr_enable
    boolean    **Definition**
    Whether the instance has disaster recovery (DR).
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].quota_address
    string    **Definition**
    Quota address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].max_msg_process_tps
    integer    **Definition**
    Maximum message TPS.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].config_ssl_need_restart_process
    boolean    **Definition**
    Whether a restart is required to configure SSL.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  instances.[N].tls_mode
    string    **Definition**
    Security protocol used by an instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  instances.[N].enable_elastic_tps
    boolean    **Definition**
    Elastic TPS switch status.
    **Constraints**
    N/A
    **Range**
    - **true**: enabled
    - **false**: disabled
    **Default Value**
    N/A
  instance_num
    integer    **Definition**
    Number of instances.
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
  "instance_num": 0,
  "instances": [
    {
      "arch_type": "string",
      "available_zone_names": [
        "string"
      ],
      "available_zones": [
        "string"
      ],
      "broker_address": "string",
      "broker_num": 0,
      "ces_version": "string",
      "charging_mode": 0,
      "config_ssl_need_restart_process": true,
      "consume_portion": 0,
      "created_at": "string",
      "cross_vpc_info": "string",
      "description": "string",
      "disk_encrypted": true,
      "disk_encrypted_key": "string",
      "dns_enable": true,
      "dr_enable": true,
      "enable_acl": true,
      "enable_elastic_tps": true,
      "enable_log_collection": true,
      "enable_publicip": true,
      "engine": "string",
      "engine_version": "string",
      "enterprise_project_id": "string",
      "extend_times": 0,
      "grpc_address": "string",
      "grpc_domain_name": "string",
      "instance_id": "string",
      "ipv6_broker_address": "string",
      "ipv6_enable": true,
      "ipv6_namesrv_address": "string",
      "maintain_begin": "string",
      "maintain_end": "string",
      "max_msg_process_tps": 0,
      "name": "string",
      "namesrv_address": "string",
      "namesrv_domain_name": "string",
      "new_spec_billing_enable": true,
      "node_num": 0,
      "produce_portion": 0,
      "product_id": "string",
      "public_broker_address": "string",
      "public_grpc_address": "string",
      "public_grpc_domain_name": "string",
      "public_namesrv_address": "string",
      "public_namesrv_domain_name": "string",
      "publicip_address": "string",
      "publicip_id": "string",
      "quota_address": "string",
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
      "subnet_cidr": "string",
      "subnet_id": "string",
      "support_features": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tls_mode": "string",
      "total_storage_space": 0,
      "type": "string",
      "used_storage_space": 0,
      "user_id": "string",
      "user_name": "string",
      "vpc_id": "string",
      "vpc_name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
