# CreateServers

This API is used to create one or more ECSs.
The V1.1 API supports all functions provided by the V1 API. Additionally, the V1.1 API supports the creation of yearly/monthly ECSs.
This is an asynchronous API. After the ECS creation request is issued, the system will return job_id. The ECS creation is still in progress. Therefore, you need to call the API described in Querying Task Execution Status to obtain the task status. When the status changes to SUCCESS, the ECS has been created.
Logging in to an ECS can be authenticated using either a key pair or password. The login using a key pair is more secure than using a password. Therefore, key pair authentication is recommended.

- Key pair

A key pair is used for ECS login authentication.
Method of calling APIs: Use the key_name field to specify the key file used for logging in to the ECS. For details

- Password

If you choose the initial password for authentication in an ECS, you can log in to the ECS using the username and its initial password. The initial password of user root is used for authentication in Linux, while that of user Administrator is used for authentication in Windows.
Method of calling APIs: Use the adminPass field to specify the initial login password of the administrator account. For details about how to use the adminPass field. If an encrypted password is required for logging in to a Linux ECS that is created using an image with Cloud-Init installed, you can use the user_data field to inject the password. For details

- Image password

If you use a Linux private image to create an ECS, you can use the image password for login authentication.
Method of calling APIs: If the image password is used, the key_name and adminPass fields do not need to be specified.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1.1/{{project_id}}/cloudservers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Identifier that guarantees idempotentness of client requests
  --server.flavorRef
    required    string    body    Specifies the flavor ID of the ECS to be created.
    
    For details about the flavors that have been released, see "Instances" in Elastic Cloud Server User Guide.
  --server.imageRef
    required    string    body    Specifies the ID of the system image used for creating ECSs. The ID is in Universally Unique Identifier (UUID) format.
    
    You can obtain the image ID from the console or by following the instructions provided in "Querying Images" in Image Management Service API Reference.
  --server.name
    required    string    body    Specifies the ECS name.
    
    For details, see [How Can I Set Sequential ECS Names When Creating Multiple ECSs?](https://support.huaweicloud.com/intl/en-us/ecs_faq/ecs_faq_0620.html)
    
    A name must comply with the following rules:
    
    The parameter value consists of 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), periods (.).
    If more than one ECS is to be created (the count value is greater than 1), the system automatically adds a hyphen followed by a four-digit incremental number, such as -0000, to the end of each ECS name. If you specify a number, the name of the first new ECS will start from the specified number. In this case, the ECS name contains a maximum of 59 characters.
    NOTE:
    ECS hostnames comply with RFC952 and RFC1123 naming rules. It is recommended that you configure hostnames using digits, letters (case sensitive), and hyphens (-). Underscores (_) are converted into hyphens (-) by default.
  --server.root_volume.volumetype
    required    string    body    Specifies the ECS system disk type, which must be one of available disk types.
    
    Currently, the value can be SSD, GPSSD, or SAS.
    SSD: specifies the ultra-high I/O disk type.
    GPSSD: specifies the general purpose SSD disk type.
    SAS: specifies the high I/O disk type.
    GPSSD2: specifies the general-purpose SSD V2 disk type.
    ESSD2: specifies the ultra-high I/O V2 disk type.
    If the specified disk type is not available in the AZ, the disk will fail to create.
    
    NOTE:
    For details about disk types, see [Disk Types and Disk Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --server.vpcid
    required    string    body    Specifies the ID of the VPC to which the ECS belongs. The value is in the format of the UUID.
    
    You can obtain the VPC ID from the management console or by following the instructions provided in "Querying VPCs" in Virtual Private Cloud API Reference.
  --dry_run
    optional    boolean    body    Specifies whether to check the request and create the ECS.
    
    true: indicates that only the request is sent, but the ECS will not be created. Check items include mandatory parameters and request format.
    If the check fails, the system returns an error.
    If the check is successful, the system returns status code 202.
    false: indicates that the request is sent and the ECS will be created if the check result is as expected.
  --server.adminPass
    optional    string    body    Specifies the initial login password of the administrator account for logging in to an ECS using password authentication. The Linux administrator is root, and the Windows administrator is Administrator.
    
    Password complexity requirements:
    Consists of 8 to 26 characters.
    Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?).
    Cannot contain the username or the username in reverse.
    The Windows ECS password cannot contain the username, the username in reverse, or more than two consecutive characters in the username.
  --server.auto_terminate_time
    optional    string    body    This parameter is not supported now and will be available soon.
    
    Specifies the time when resources will be automatically released.
    
    The value is in the format of "yyyy-MM-ddTHH:mm:ssZ" in UTC+0 and complies with ISO8601.
    
    If the value of second (ss) is not 00, the system automatically sets to the current value of minute (mm).
    
    The minimum release time is half an hour later than the current time.
    
    The maximum release time is three years later than the current time.
    
    For example, set the value to 2020-09-25T12:05:00Z.
    
    NOTE:
    This function is supported by pay-per-use ECSs only.
  --server.availability_zone
    optional    string    body    Specifies the AZ where the ECS is located.
    
    NOTE:
    If this parameter is not specified, the system automatically selects an AZ.
    
    You can obtain the value of this parameter by referring to [Querying AZs](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_03_1801.html) or [Regions and Endpoints](https://developer.huaweicloud.com/intl/en-us/endpoint?ECS).
  --server.batch_create_in_multi_az
    optional    boolean    body    Specifies whether ECSs can be deployed in multiple random AZs.
    
    - “true”：The batch created ECSs are deployed in multiple AZs.
    - “false”：The batch created ECSs are deployed in a single AZ.
    
    > 说明：
    > 
    > This parameter is valid when availability_zone is left blank.
  --server.count
    optional    integer    body    Specifies the number of ECSs to be created.
    
    Note:
    
    If this parameter is not specified, the default value is 1.
    If chargingMode in the extendparam parameter is set to postPaid, the ECS is billed in pay-per-use payments, and a tenant can create a maximum of 100 ECSs.
    If chargingMode in the extendparam parameter is set to prePaid, the ECS is billed in yearly/monthly payments, and a tenant can create a maximum of 100 ECSs. A maximum of 400 resources can be purchased at a time. For example, a purchased ECS includes mandatory resources, such as one cloud server and one system disk, and other optional resources, such as data disks, EIP, and bandwidth. All of these are included in 400 resources. The system will report an error when the number of resources exceeds 400.
  --server.cpu_options.hw:cpu_threads
    optional    integer    body    Specifies the number of CPU hyperthreads, which determines whether to enable CPU hyper-threading.
    
    Values: 1 and 2
    
    1: Disable hyper-threading.
    2: Enable hyper-threading.
    The value of this parameter is the hw:cpu_threads value in extra_specs of the flavor. Both hw:cpu_policy and hw:cpu_threads must exist in the target flavor and must be set to dedicated and 2, respectively.
  --server.data_volumes.[N].cluster_id
    optional    string    body    Specifies the ID of the storage pool used by an ECS data disk.
  --server.data_volumes.[N].cluster_type
    optional    string    body    Specifies the storage type of an ECS data disk.
    
    Enumerated values of the storage type:
    - DSS: dedicated storage type.
  --server.data_volumes.[N].data_image_id
    optional    string    body    Specifies ID of the data image. The value is in UUID format.
    
    If data disks are created using a data disk image, this parameter is mandatory and it does not support metadata.
  --server.data_volumes.[N].delete_on_termination
    optional    boolean    body    Specifies whether the EIP is released when the ECS where the EIP is bound is deleted.
    
    true: The EIP is released when the ECS is deleted.
    false: The EIP is not released when the ECS is deleted.
    The default value is false.
    
    NOTE:
    This parameter is available only for pay-per-use EIPs.
  --server.data_volumes.[N].extendparam.resourceSpecCode
    optional    string    body    Specifies the code of the disk specifications, such as SATA, SAS, or SSD.
    
    NOTE:
    This field has been discarded.
  --server.data_volumes.[N].extendparam.resourceType
    optional    string    body    Specifies the resource type.
    
    NOTE:
    This field has been discarded.
  --server.data_volumes.[N].extendparam.snapshotId
    optional    string    body    Specifies the snapshot ID or ID of the original data disk contained in the full-ECS image.
    
    Application scenarios:
    
    This parameter is used if an ECS is created using a full-ECS image, and the image contains one or more data disks.
    
    If you use a full-ECS image to create an ECS, the system automatically restores the data type and data from the data disks in the image. The snapshotId parameter allows you to specify the disk type for the original data disk after restoration.
    
    NOTE:
    You are advised to set snapshotId for each original data disk. Otherwise, the original data disks without snapshotId specified will use the default settings.
    If you are required to change a disk size, ensure that the changed disk size is greater than or equal to the size of the original data disk. Otherwise, restoring data of the original data disk will fail.
    Working rules:
    
    snapshotId uniquely identifies an original data disk contained in a full-ECS image. You can use snapshotId to obtain the information of the original data disk for data restoration.
    
    Obtaining snapshotId through the management console:
    
    Log in to the management console, choose Elastic Volume Service > Snapshot. Then, use the name of the original data disk to find the snapshot ID or the original disk ID.
    
    Obtaining snapshotId through the API:
    
    If you have obtained the full-ECS image ID, obtain the Cloud Backup and Recovery (CBR) or Cloud Server Backup Service (CSBS) backup ID associated with the full-ECS image ID by following the instructions provided in the API for querying image details.
    If CBR backup is used, use the CBR backup ID to obtain the backup. The resource_id or snapshot_id contained in the children field in the response is the desired snapshotId. For details, see the API for "Querying a Specified Backup" in Cloud Backup and Recovery User Guide.
    If CSBS backup is used, use the CSBS backup ID to obtain the backup. The source_volume_id or snapshot_id contained in the volume_backups field in the response is the desired snapshotId. For details, see the API for "Querying a Single Backup" in Cloud Server Backup Service User Guide.
  --server.data_volumes.[N].hw:passthrough
    optional    boolean    body    Indicates whether the data volume uses a SCSI lock.
    
    If this parameter is set to true, the disk device type is SCSI, which allows ECS OSs to directly access the underlying storage media. SCSI reservation commands are supported.
    If this parameter is set to false, the disk device type is VBD, which supports only simple SCSI read/write commands.
    If this parameter does not appear, the disk device type is VBD.
    NOTE:
    This parameter is of boolean type. If a non-boolean character is imported, the parameter value is set to false.
  --server.data_volumes.[N].iops
    optional    integer    body    Configure IOPS for EVS disks. This parameter is mandatory when EVS disks of the GPSSD2 or ESSD2 type are purchased.This parameter cannot be set for other types.
    
    explanation：
    1、For details about the IOPS size range of GPSSD2 and ESSD2, see the EVS disk performance data table in the EVS disk types and performance introduction. (https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)
    2、Only supported on demand.
  --server.data_volumes.[N].metadata.__system__cmkid
    optional    string    body    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.
    
    NOTE:
    For details about how to obtain the CMK ID, see [Querying the List of CMKs](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  --server.data_volumes.[N].metadata.__system__encrypted
    optional    string    body    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).
    
    If this parameter does not exist, the disk will not be encrypted by default.
  --server.data_volumes.[N].multiattach
    optional    boolean    body    Specifies the shared disk information.
    true: indicates that the created disk is a shared disk.
    false: indicates that the created disk is a common EVS disk.
    NOTE:
    The shareable field is not used anymore. If both shareable and multiattach must be used, ensure that the values of the two fields are the same. If this parameter is not specified, common EVS disks are created by default.
  --server.data_volumes.[N].shareable
    optional    boolean    body    Specifies whether the disk is shared. The value can be true (specifies a shared disk) or false (a common EVS disk).
    
    NOTE:
    This field has been discarded. Use multiattach.
  --server.data_volumes.[N].size
    optional    integer    body    Specifies the data disk size, in GB. The value ranges from 10 to 32768.
    When you use a data disk image to create a data disk, ensure that the value of this parameter is greater than or equal to the size of the source data disk that is used to create the data disk image."
  --server.data_volumes.[N].throughput
    optional    integer    body    Configure the throughput for the EVS disk. The unit is MiB/s. This parameter is mandatory when you purchase an EVS disk of the GPSSD2 type. This parameter cannot be set for other types.
    
    explanation：
    1、For details about the throughput range of the GPSSD2 type, see the EVS disk performance data table in the EVS disk types and performance introduction section (https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html).
    2、Only supported on demand.
  --server.data_volumes.[N].volumetype
    optional    string    body    Specifies the type of the ECS data disk, which must be one of available disk types.
    
    Currently, the value can be SSD, GPSSD, or SAS.
    SSD: specifies the ultra-high I/O disk type.
    GPSSD: specifies the general purpose SSD disk type.
    SAS: specifies the high I/O disk type.
    GPSSD2: specifies the general-purpose SSD V2 disk type.
    ESSD2: specifies the ultra-high I/O V2 disk type.
    If the specified disk type is not available in the AZ, the disk will fail to create.
    
    NOTE:
    For details about disk types, see [Disk Types and Disk Performance](https://support.huaweicloud.com/intl/en-us/productdesc-evs/en-us_topic_0014580744.html).
  --server.description
    optional    string    body    Specifies the description of the ECS, which is empty by default.Can contain a maximum of 85 characters.Cannot contain an angle bracket < or >.
  --server.enclave_options.enabled
    optional    boolean    body    -
  --server.extendparam.CB_CSBS_BACKUP
    optional    string    body    Details about the cloud backup policy and cloud backup vault. The options are as follows: backup policy ID and cloud backup vault ID.
  --server.extendparam.chargingMode
    optional    string    body    Specifies the billing mode.
    
    Options:
    
    prePaid: indicates the yearly/monthly billing mode.
    postPaid: indicates the pay-per-use billing mode.
    The default value is postPaid.
    NOTE:
    When chargingMode is set to prePaid (indicating that the created ECS is billed in yearly/monthly payments) and the ECS is logged in using an SSH key, op_svc_userid in metadata is mandatory.
  --server.extendparam.diskPrior
    optional    string    body    Specifies whether to support the function of creating a disk and then ECS.
    
    - true: enables this function.
    - false: disables this function.
  --server.extendparam.enterprise_project_id
    optional    string    body    Specifies the ECS that is bound to an enterprise project.
    To obtain the ECSs bound to all enterprise projects of the user, set all_granted_eps.
  --server.extendparam.interruption_policy
    optional    string    body    Specifies the spot ECS interruption policy, which can only be set to immediate currently.
    
    NOTE:
    - When interruption_policy is set to immediate, the spot ECS will be immediately released if specified conditions are met.
  --server.extendparam.isAutoPay
    optional    string    body    Specifies whether the order is automatically or manually paid.
    
    true: The order will be automatically paid.
    false: The order must be manually paid.
    NOTE:
    This parameter is valid when chargingMode is set to prePaid. If this parameter is not specified, the order must be manually paid by default.
  --server.extendparam.isAutoRenew
    optional    string    body    Specifies whether auto renew is enabled.
    
    true: indicates that auto renew is enabled.
    false: indicates that auto renew is disabled.
    NOTE:
    This parameter is valid when chargingMode is set to prePaid. If this parameter is not specified, auto renew is disabled by default.
  --server.extendparam.marketType
    optional    string    body    Specifies a spot ECS. When creating a spot ECS, set the parameter value to spot.
    
    NOTE:
    This parameter takes effect only when chargingMode is set to postPaid and marketType is set to spot.
  --server.extendparam.periodNum
    optional    integer    body    Specifies the number of subscription periods.
    
    Options:
    
    If periodType is month, the value ranges from 1 to 9.
    If periodType is year, the value ranges from 1 to 3.
    NOTE:
    This parameter is valid and mandatory if chargingMode is set to prePaid.
    The parameter value must be a positive integer.
  --server.extendparam.periodType
    optional    string    body    Specifies the subscription period.
    
    Options:
    
    month: indicates that the subscription is in the unit of month.
    year: indicates that the subscription is in the unit of year.
    NOTE:
    This parameter is valid and mandatory if chargingMode is set to prePaid.
  --server.extendparam.regionID
    optional    string    body    Specifies the ID of the [region where the ECS resides](https://developer.huaweicloud.com/intl/en-us/endpoint?ECS).
  --server.extendparam.spotPrice
    optional    string    body    Specifies the highest price per hour you accept for a spot ECS.
    
    NOTE:
    This parameter takes effect only when chargingMode is set to postPaid and marketType is set to spot.
    When chargingMode is set to postPaid and marketType is set to spot, if the spotPrice parameter is not specified or specified to null, the pay-per-use price is used by default.
    The spotPrice value must be less than or equal to the pay-per-use price and greater than or equal to the ECS market price.
  --server.extendparam.spot_duration_count
    optional    integer    body    Specifies the number of time periods in the service duration.
    
    NOTE:
    - This parameter is valid only when spot_duration_hours is greater than zero.
    - If spot_duration_hours is set to a value smaller than 6, spot_duration_count must be 1.
    - If spot_duration_hours is set to 6, spot_duration_count must be greater than or equal to 1.
    
    The maximum value of spot_duration_count is automatically set by the system and can be obtained from the cond:spot_block:operation:longest_duration_count field of flavor parameter extra_specs.
  --server.extendparam.spot_duration_hours
    optional    integer    body    Specifies the service duration of the spot ECS.
    
    NOTE:
    This parameter is valid only when interruption_policy is set to immediate.
    The spot_duration_hours value must be greater than zero. Its maximum value is automatically set by the system and can be obtained from the cond:spot_block:operation:longest_duration_hours field of flavor parameter extra_specs.
  --server.extendparam.support_auto_recovery
    optional    boolean    body    Specifies whether to enable automatic ECS recovery.
    
    true: enables this function.
    false: disables this function.
    NOTE:
    This parameter is of boolean type. If a non-boolean character is imported, the parameter value is set to false.
  --server.isAutoRename
    optional    boolean    body    Specifies whether duplicate ECS names are allowed when multiple ECSs are to be created in a batch. This parameter takes effect when the number of ECSs to be created is greater than 1.
    The default value is False.
    - True: indicates that the names can be duplicated.
    - False: indicates that the names cannot be duplicated.
  --server.key_name
    optional    string    body    Specifies the name of the SSH key used for logging in to the ECS.
    
    Keys can be created using the key creating API [Creating and Importing an SSH Key Pair](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0020212678.html) or obtained using the SSH key query API [Querying SSH Key Pairs](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_03_1201.html).
    
    Note:
    
    If chargeMode in the extendparam parameter of a created ECS is set to prePaid, which indicates that the ECS is billed in yearly/monthly payments, the key_name parameter must be used with the metadata parameter. For details, see [metadata Field Description for Creating ECSs](https://support.huaweicloud.com/intl/en-us/api-ecs/en-us_topic_0167957246.html#EN-US_TOPIC_0167957246__section1574435185018) and example request 1.
  --server.metadata.{*}
    optional    string    body    Specifies the ECS metadata.
    
    You can use metadata to customize key-value pairs.
    
    NOTE:
    A maximum of 10 key-value pairs can be injected.
    A metadata key consists of 1 to 255 characters and contains only uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), colons (:), and decimal points (.).
    A metadata value consists of a maximum of 255 characters.
    For details about reserved key-value pairs
  --server.metadata_options.http_endpoint
    optional    string    body    Whether to disable the IMDS service.
  --server.metadata_options.http_tokens
    optional    string    body    Whether a token is required.
  --server.nics.[N].allowed_address_pairs.[N].ip_address
    optional    string    body    Specifies the IP address.
    The IP address cannot be 0.0.0.0/0.
    Configure an independent security group for the port if a large CIDR block (subnet mask less than 24) is configured for parameter allowed_address_pairs.
  --server.nics.[N].allowed_address_pairs.[N].mac_address
    optional    string    body    Specifies the MAC address.
  --server.nics.[N].efi_enable
    optional    boolean    body    Enables the EFI capability of the NIC. This parameter is valid only for secondary NICs.
  --server.nics.[N].ip_address
    optional    string    body    Specifies the IP address of the NIC used by the ECS. The value is an IPv4 address.
    
    Constraints:
    
    If this parameter is left blank or set to "", an unused IP address in the subnet is automatically assigned as the IP address of the NIC.
    If this parameter is specified, its value must be an unused IP address in the network segment of the subnet.
  --server.nics.[N].ipv6_bandwidth.id
    optional    string    body    Specifies the ID of an IPv6 bandwidth.
  --server.nics.[N].ipv6_enable
    optional    boolean    body    Indicates whether to support IPv6 addresses.
    
    If this parameter is set to true, the NIC supports IPv6 addresses.
  --server.nics.[N].port_id
    optional    string    body    Network card ID, UUID format. When this field is not empty, it means the specified network card is mounted. port_id and subnet_id cannot be empty at the same time.
    The network card ID can be queried from the "Query Port List" section of the virtual private cloud.
    constraint:
    The network card status must be DOWN.
    The vpcid of the network card must be consistent with the incoming vpcid.
    When port_id and subnet_id exist at the same time, port_id is used first. When the selected port_id is not empty, it means that the elastic network card is used at this time, and parameters such as security_groups and ip_address do not take effect.
  --server.nics.[N].subnet_id
    optional    string    body    Specifies the subnet of the ECS.
    
    The value must be the ID of the subnet created in the VPC specified by vpcid and in the format of the UUID.
    
    You can obtain the parameter value by calling a VPC API for [Querying Subnet Details](https://support.huaweicloud.com/intl/en-us/api-vpc/vpc_subnet01_0002.html).
  --server.os:scheduler_hints.dedicated_host_id
    optional    string    body    Specifies the dedicated host ID.
    
    NOTE:
    A DeH ID takes effect only when tenancy is set to dedicated.
  --server.os:scheduler_hints.group
    optional    string    body    Specifies an ECS group ID, which is in UUID format.
    
    Obtain the parameter value from the console or by performing operations provided in [Querying ECS Groups](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_03_1402.html).
    
    NOTE:
    Ensure that the ECS group uses the anti-affinity policy. You are not advised to use other policies.
  --server.os:scheduler_hints.tenancy
    optional    string    body    Creates ECSs on a dedicated or shared host.
    
    The value of this parameter can be dedicated or shared.
  --server.publicip.delete_on_termination
    optional    boolean    body    Specifies whether the EIP is released when the ECS where the EIP is bound is deleted.
    
    true: The EIP is released when the ECS is deleted.
    false: The EIP is not released when the ECS is deleted.
    The default value is false.
    
    NOTE:
    This parameter is available only for pay-per-use EIPs.
  --server.publicip.eip.bandwidth.chargemode
    optional    string    body    Specifies the bandwidth billing mode.
    
    If the field value is traffic, the ECS is billed by traffic.
    If the field value is others, creating the ECS will fail.
  --server.publicip.eip.bandwidth.id
    optional    string    body    带宽ID，创建WHOLE类型带宽的弹性IP时可以指定之前的共享带宽创建。
    
    取值范围：WHOLE类型的带宽ID。
    
    > 说明：
    > 
    > 当创建WHOLE类型的带宽时，该字段必选。
  --server.publicip.eip.bandwidth.sharetype
    optional    string    body    Specifies the bandwidth sharing type.
    
    Enumerated values: PER (indicates exclusive bandwidth) and WHOLE (indicates sharing)
  --server.publicip.eip.bandwidth.size
    optional    integer    body    Specifies the bandwidth size.
    
    Specifies the bandwidth (Mbit/s). The value ranges from 1 to 300.
    
    The specific range may vary depending on the configuration in each region. You can see the bandwidth range of each region on the management console.
    
    The minimum increment for bandwidth adjustment varies depending on the bandwidth range.
    The minimum increment is 1 Mbit/s if the allowed bandwidth ranges from 0 Mbit/s to 300 Mbit/s (with 300 Mbit/s included).
    The minimum increment is 50 Mbit/s if the allowed bandwidth ranges from 300 Mbit/s to 1000 Mbit/s (with 1000 Mbit/s included).
    The minimum increment is 500 Mbit/s if the allowed bandwidth is greater than 1000 Mbit/s.
    NOTE:
    This parameter is mandatory when sharetype is set to PER and is optional when sharetype is set to WHOLE with an ID specified.
  --server.publicip.eip.extendparam.chargingMode
    optional    string    body    Specifies the billing mode of an EIP.
    Options:prePaid: indicates the yearly/monthly billing mode.
    postPaid: indicates the pay-per-use billing mode.
  --server.publicip.eip.iptype
    optional    string    body    Specifies the EIP type.
    
    For details, see the publicip field description in [Assigning an EIP](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0001.html).
  --server.publicip.id
    optional    string    body    Specifies the ID of the existing EIP assigned to the ECS to be created. The value is in UUID format.
    
    Only EIPs in DOWN state can be assigned.
  --server.root_volume.cluster_id
    optional    string    body    Specifies the ID of the storage pool used by an ECS data disk.
  --server.root_volume.cluster_type
    optional    string    body    Specifies the storage type of an ECS data disk.
    
    Enumerated values of the storage type:
    - DSS: dedicated storage type.
  --server.root_volume.extendparam.resourceSpecCode
    optional    string    body    Specifies the code of the disk specifications, such as SATA, SAS, or SSD.
    
    NOTE:
    This field has been discarded.
  --server.root_volume.extendparam.resourceType
    optional    string    body    Specifies the resource type.
    
    NOTE:
    This field has been discarded.
  --server.root_volume.extendparam.snapshotId
    optional    string    body    Specifies the snapshot ID or ID of the original data disk contained in the full-ECS image.
    
    Application scenarios:
    
    This parameter is used if an ECS is created using a full-ECS image, and the image contains one or more data disks.
    
    If you use a full-ECS image to create an ECS, the system automatically restores the data type and data from the data disks in the image. The snapshotId parameter allows you to specify the disk type for the original data disk after restoration.
    
    NOTE:
    You are advised to set snapshotId for each original data disk. Otherwise, the original data disks without snapshotId specified will use the default settings.
    If you are required to change a disk size, ensure that the changed disk size is greater than or equal to the size of the original data disk. Otherwise, restoring data of the original data disk will fail.
    Working rules:
    
    snapshotId uniquely identifies an original data disk contained in a full-ECS image. You can use snapshotId to obtain the information of the original data disk for data restoration.
    
    Obtaining snapshotId through the management console:
    
    Log in to the management console, choose Elastic Volume Service > Snapshot. Then, use the name of the original data disk to find the snapshot ID or the original disk ID.
    
    Obtaining snapshotId through the API:
    
    If you have obtained the full-ECS image ID, obtain the Cloud Backup and Recovery (CBR) or Cloud Server Backup Service (CSBS) backup ID associated with the full-ECS image ID by following the instructions provided in the API for querying image details.
    If CBR backup is used, use the CBR backup ID to obtain the backup. The resource_id or snapshot_id contained in the children field in the response is the desired snapshotId. For details, see the API for "Querying a Specified Backup" in Cloud Backup and Recovery User Guide.
    If CSBS backup is used, use the CSBS backup ID to obtain the backup. The source_volume_id or snapshot_id contained in the volume_backups field in the response is the desired snapshotId. For details, see the API for "Querying a Single Backup" in Cloud Server Backup Service User Guide.
  --server.root_volume.hw:passthrough
    optional    boolean    body    Pay attention to this parameter if your ECS is SDI-compliant. If the value of this parameter is true, the created disk is of SCSI type.
    
    Serial digital interface (SDI) only supports EVS disks whose device type is SCSI. There are three types of SDI: SDI storage interfaces, SDI network interfaces, and SDI integrated storage and network interfaces.
    
    Only c6x_4 and c6ie_4 ECS specifications support SDI.
    
    NOTE:
    This parameter is of boolean type. If a non-boolean character is imported, the parameter value is set to false.
  --server.root_volume.iops
    optional    integer    body    Configure IOPS for EVS disks. This parameter is mandatory when EVS disks of the GPSSD2 or ESSD2 type are purchased.This parameter cannot be set for other types.
    
    explanation：
    1、For details about the IOPS size range of GPSSD2 and ESSD2, see the EVS disk performance data table in the EVS disk types and performance introduction. (https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)
    2、Only supported on demand.
  --server.root_volume.metadata.__system__cmkid
    optional    string    body    Specifies the CMK ID, which indicates encryption in metadata. This parameter is used with __system__encrypted.
    
    NOTE:
    
    - For details about how to obtain the CMK ID, [see Querying the List of CMKs](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).
  --server.root_volume.metadata.__system__encrypted
    optional    string    body    Specifies encryption in metadata. The value can be 0 (encryption disabled) or 1 (encryption enabled).
    
    If this parameter does not exist, the disk will not be encrypted by default.
  --server.root_volume.size
    optional    integer    body    Specifies the system disk size, in GB. The value ranges from 1 to 1024.
    
    Constraints:
    
    The system disk size must be greater than or equal to the minimum system disk size supported by the image (min_disk attribute of the image).
    If this parameter is not specified or is set to 0, the default system disk size is the minimum value of the system disk in the image (min_disk attribute of the image).
    NOTE:
    To obtain the minimum system disk size (min_disk) of an image, click the image on the management console for its details. Alternatively, call the native OpenStack API for querying details about an image. For details, see "Querying Image Details (Native OpenStack)" in Image Management Service API Reference.
  --server.root_volume.throughput
    optional    integer    body    Configure the throughput for the EVS disk. The unit is MiB/s. This parameter is mandatory when you purchase an EVS disk of the GPSSD2 type. This parameter cannot be set for other types.
    
    explanation：
    1、For details about the throughput range of the GPSSD2 type, see the EVS disk performance data table in the EVS disk types and performance introduction section (https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html).
    2、Only supported on demand.
  --server.security_groups.[N].id
    optional    string    body    Specifies the ID of the security group to which an ECS is to be added. The configuration will take effect on the NICs of the ECS. You need to specify the ID of an existing security group in UUID format. Otherwise, the default security group will be used at the underlying layer.
  --server.security_options.secure_boot_enabled
    optional    boolean    body    Specifies the instance of security boot, which determines whether to enable secure boot
  --server.security_options.tpm_enabled
    optional    boolean    body    Specifies the instance of tpm security boot, which determines whether to enable tpm secure boot
  --server.serial_console_options.enabled
    optional    boolean    body    -
  --server.server_tags.[N].key
    optional    string    body    Specifies the tag key.
    
    The key can contain a maximum of 36 Unicode characters. It cannot be left blank, or contain ASCII (0-31) or the following characters: =*<>\,|/
    
    The tag key of an ECS must be unique.
  --server.server_tags.[N].value
    optional    string    body    Specifies the tag value.
    
    The value can contain a maximum of 43 Unicode characters and can be left blank. It cannot contain ASCII (0-31) or the following characters: =*<>\,|
  --server.tags.[N]
    optional    array<string>    body    Specifies the tags of an ECS.
    
    A tag is in the format of "key.value", where the maximum lengths of key and value are 36 and 43 characters, respectively.
    
    When adding a tag to an ECS, ensure that the tag complies with the following requirements:
    
    The key of the tag can contain only uppercase letters, lowercase letters, digits, underscores (_), and hyphens (-).
    The value of the tag can contain only uppercase letters, lowercase letters, digits, underscores (_), hyphens (-), and periods (.).
    NOTE:
    When you create ECSs, one ECS supports up to 10 tags.
    The functions of the server_tags field newly added to the public cloud are the same as those of the tags field, but the former supports more keys and values. Therefore, the server_tags field is recommended.
  --server.user_data
    optional    string    body    Specifies the user data to be injected to the ECS during the creation. Text and text files can be injected.
    
    NOTE:
    The content of user_data must be encoded with base64.
    The maximum size of the content to be injected (before encoding) is 32 KB.
    For more information about the user data to be injected, see [Injecting User Data into ECSs](https://support.huaweicloud.com/intl/en-us/usermanual-ecs/en-us_topic_0032380449.html) in Elastic Cloud Server User Guide.
    
    Examples
    
    Before base64 encoding:
    
    - Linux
    
    ```
    #! /bin/bash
    echo user_test >> /home/user.txt
    ```
    
    - Windows
    
    ```
    rem cmd
    echo 111 > c:\\aaa.tx
    ```
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS CreateServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS CreateServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "server": {
      "adminPass": "Pass@Ecs",
      "auto_terminate_time": "2020-01-19T03:30:52Z",
      "availability_zone": "cn-north-1a",
      "batch_create_in_multi_az": false,
      "count": 1,
      "cpu_options": {
        "hw:cpu_threads": 1
      },
      "data_volumes": [
        {
          "cluster_id": "157ee789-03ea-45b1-a698-76c92660dd83",
          "cluster_type": "DSS",
          "data_image_id": "6242ef48-4d35-49c8-8711-a6e54902e44a",
          "delete_on_termination": false,
          "extendparam": {
            "resourceSpecCode": "SAS",
            "resourceType": "aei",
            "snapshotId": "ef020653-9742-4d24-8672-10af42c9702b"
          },
          "hw:passthrough": false,
          "iops": 0,
          "metadata": {
            "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
            "__system__encrypted": "0"
          },
          "multiattach": false,
          "shareable": false,
          "size": 40,
          "throughput": 0,
          "volumetype": "SAS"
        }
      ],
      "description": "ecs test server",
      "enclave_options": {
        "enabled": true
      },
      "extendparam": {
        "CB_CSBS_BACKUP": "{\"policy_id\":\"fdcaa27d-5be4-4f61-afe3-09ff79162c04\",\"vault_id\":\"332a9408-463f-436a-9e92-78dad95d1ac4\"}",
        "chargingMode": "postPaid",
        "diskPrior": "string",
        "enterprise_project_id": "f8e0ecc8-3825-4ee8-9596-fb4258ffdcbb",
        "interruption_policy": "immediate",
        "isAutoPay": "true",
        "isAutoRenew": "true",
        "marketType": "spot",
        "periodNum": 1,
        "periodType": "month",
        "regionID": "cn-north-1",
        "spotPrice": "0.91",
        "spot_duration_count": 1,
        "spot_duration_hours": 60,
        "support_auto_recovery": false
      },
      "flavorRef": "s3.xlarge.2",
      "imageRef": "1189efbf-d48b-46ad-a823-94b942e2a666",
      "isAutoRename": false,
      "key_name": "sshkey-123",
      "metadata": {
        "{*}": "value"
      },
      "metadata_options": {
        "http_endpoint": "enabled",
        "http_tokens": "optional"
      },
      "name": "newserver",
      "nics": [
        {
          "allowed_address_pairs": [
            {
              "ip_address": "string",
              "mac_address": "string"
            }
          ],
          "efi_enable": true,
          "ip_address": " 192.168.0.128",
          "ipv6_bandwidth": {
            "id": "string"
          },
          "ipv6_enable": true,
          "port_id": "",
          "subnet_id": "157ee789-03ea-45b1-a698-76c92660dd83"
        }
      ],
      "os:scheduler_hints": {
        "dedicated_host_id": "string",
        "group": "607ca48f-814c-4293-8706-300564d54620",
        "tenancy": "shared"
      },
      "publicip": {
        "delete_on_termination": false,
        "eip": {
          "bandwidth": {
            "chargemode": "traffic",
            "id": "157ee789-03ea-45b1-a698-76c926606666",
            "sharetype": "PER",
            "size": 10
          },
          "extendparam": {
            "chargingMode": "prePaid"
          },
          "iptype": "5_bgp"
        },
        "id": "507ca48f-814c-4293-8706-300564d56666"
      },
      "root_volume": {
        "cluster_id": "157ee789-03ea-45b1-a698-76c92660dd83",
        "cluster_type": "DSS",
        "extendparam": {
          "resourceSpecCode": "SATA",
          "resourceType": "aei",
          "snapshotId": "157ee789-03ea-45b1-a698-76c926606666"
        },
        "hw:passthrough": false,
        "iops": 0,
        "metadata": {
          "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
          "__system__encrypted": "0"
        },
        "size": 40,
        "throughput": 0,
        "volumetype": "SATA"
      },
      "security_groups": [
        {
          "id": "507ca48f-814c-4293-8706-300564d54620"
        }
      ],
      "security_options": {
        "secure_boot_enabled": true,
        "tpm_enabled": true
      },
      "serial_console_options": {
        "enabled": true
      },
      "server_tags": [
        {
          "key": "test",
          "value": "test"
        }
      ],
      "tags": [
        {}
      ],
      "user_data": "IyEvYmluL2Jhc2gKL2Jpbi9zdQplY2hvICJJIGFtIGluIHlvdSEiCg==",
      "vpcid": "0dae26c9-9a70-4392-93f3-87d531156666"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS CreateServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the returned task ID after delivering the task. You can query the task progress using this ID. For details how to query the execution status of the task based on the task ID
  order_id
    string    Specifies the order ID. This parameter is returned for the creation of a yearly/monthly ECS.
  serverIds.[N]
    array<string>    Specifies ECS IDs.
    
    NOTE:
    The details about an ECS are obtained by ECS ID. If the system returns a 404 error, the ECS is being created, or creating the ECS failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "ff8080816ed97546016ed9dfd7bc0001",
  "order_id": "CS191206142235XTG"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
