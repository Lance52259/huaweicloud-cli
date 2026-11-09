# CreateServers

创建一台或多台云服务器。

指该接口兼容《弹性云服务器接口参考》创建云服务器v1的功能，同时合入新功能，支持创建[包年/包月](https://support.huaweicloud.com/productdesc-ecs/ecs_01_0065.html)的弹性云服务器。

弹性云服务器的登录鉴权方式包括两种：密钥对、密码。为安全起见，推荐使用密钥对方式。

- 密钥对

指使用密钥对作为弹性云服务器的鉴权方式。

接口调用方法：使用key_name字段，指定弹性云服务器登录时使用的密钥文件。

- 密码

指使用设置初始密码方式作为弹性云服务器的鉴权方式，此时，您可以通过用户名密码方式登录弹性云服务器，Linux操作系统时为root用户的初始密码，Windows操作系统时为Administrator用户的初始密码。

接口调用方法：使用adminPass字段，指定管理员帐号的初始登录密码。对于镜像已安装Cloud-init的Linux云服务器，如果需要使用密文密码，可以使用user_data字段进行密码注入。

> 对于安装Cloud-init镜像的Linux云服务器云主机，若指定user_data字段，则adminPass字段无效。

购买操作示例：
- [使用API购买ECS过程中常见问题及处理方法](https://support.huaweicloud.com/api-ecs/ecs_04_0007.html)
- [获取Token并检验Token的有效期 ](https://support.huaweicloud.com/api-ecs/ecs_04_0008.html)

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1.1/{{project_id}}/cloudservers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    保证客户端请求幂等性的标识
  --server.flavorRef
    required    string    body    待创建云服务器的系统规格的ID。
    
    可通过 [规格列表接口](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=ECS&api=ListFlavors) 查询，该接口支持通过 availability_zone 参数过滤出待创建云服务器可用区下可用的规格。
    
    已上线的规格请参见《[弹性云服务器产品介绍](https://support.huaweicloud.com/ecs/index.html)》的“实例类型与规格”章节。
  --server.imageRef
    required    string    body    待创建云服务器的系统镜像，需要指定已创建镜像的ID，ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。
    
    镜像的ID可以从镜像服务的 [查询镜像列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IMS&api=ListImages) 接口获取，该接口可根据 __imagetype、__os_type 等参数过滤选择合适镜像。
  --server.name
    required    string    body    云服务器名称。
    
    取值范围：
    
    - 只能由中文字符、英文字母、数字及“_”、“-”、“.”组成，且长度为[1-64]个字符。
    - 创建的云服务器器数量（count字段对应的值）大于1时，为区分不同云服务器，创建过程中系统会自动在名称后加“-0000”的类似标记。故此时名称的长度为[1-59]个字符。
    
    > 说明：
    > 
    > 云服务器虚拟机内部(hostname)命名规则遵循 RFC 952和RFC 1123命名规范，建议使用a-zA-z或0-9以及中划线"-"组成的名称命名，"_"将在弹性云服务器内部默认转化为"-"。
  --server.root_volume.volumetype
    required    string    body    云服务器系统盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。 
    
    - SATA：普通IO磁盘类型。 
    - SAS：高IO磁盘类型。 
    - SSD：超高IO磁盘类型。 
    - GPSSD：为通用型SSD磁盘类型。 
    - co-p1：高IO (性能优化Ⅰ型)。 
    - uh-l1：超高IO (时延优化)。 
    - ESSD：为极速IO磁盘类型。 
    - GPSSD2：通用型SSD V2磁盘类型。 
    - ESSD2：极速型SSD V2磁盘类型。 
    
    > 说明：
    > 
    > 对于HANA云服务器、HL1型云服务器、HL2型云服务器，需使用co-p1和uh-l1两种磁盘类型。对于其他类型的云服务器，不能使用co-p1和uh-l1两种磁盘类型。 
    了解不同磁盘类型的详细信息，请参见 [磁盘类型及性能介绍](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。 
    获取region可用的卷类型，请参见[查询云硬盘类型列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=EVS&api=CinderListVolumeTypes)
  --server.vpcid
    required    string    body    待创建云服务器所属虚拟私有云（简称VPC），需要指定已创建VPC的ID，UUID格式。
    
    可通过 [查询VPC列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=VPC&api=ListVpcs) 接口查询。
  --dry_run
    optional    boolean    body    是否只预检此次请求。
    
    true：发送检查请求，不会创建实例。检查项包括是否填写了必需参数、请求格式等。
    如果检查不通过，则返回对应错误。
    如果检查通过，则返回202状态码。
    false：发送正常请求，通过检查后并且执行创建云服务器请求。
  --server.adminPass
    optional    string    body    如果需要使用密码方式登录云服务器，可使用adminPass字段指定云服务器管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。具体使用方法请参见背景信息（设置登录鉴权方式）。
    
    密码复杂度要求： 
    
    - 长度为8-26位。 
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。
    - 密码不能包含用户名或用户名的逆序。 
    - Windows系统密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
  --server.auto_terminate_time
    optional    string    body    弹性云服务器定时删除时间。
    
    时间格式例如：2020-01-19T03:30:52Z
  --server.availability_zone
    optional    string    body    待创建云服务器所在的可用分区，需要指定可用分区（AZ）的名称。
    
    可通过接口 [查询可用区列表接口](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=ECS&api=NovaListAvailabilityZones) 获取，也可参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)获取。
  --server.batch_create_in_multi_az
    optional    boolean    body    是否支持随机多AZ部署。
    
    - “true”：批量创建的ecs部署在多个AZ上
    - “false”：批量创建的ecs部署在单个AZ上
    
    > 说明：
    > 
    > 当availability_zone为空时该字段生效。
  --server.count
    optional    integer    body    创建云服务器数量。
    
    约束：
    
    - 不传该字段时默认取值为1。
    - 租户的配额足够时，最大值为100。
  --server.cpu_options.hw:cpu_threads
    optional    integer    body    CPU超线程数， 决定CPU是否开启超线程。取值范围：1，2。
    
    - 1: 关闭超线程。
    - 2: 打开超线程。
    
    取值不能大于flavor中的   hw:cpu_threads，并且目标flavor配置需满足 "hw:cpu_policy": "dedicated","hw:cpu_threads": "2"需要同时满足如下条件，才能设置为“关闭超线程”
    
    - 只能在实例创建或者resize时指定。
    - 只有目标flavor的extra_specs参数：
    - 存在“hw:cpu_policy”并取值为“dedicated”。
    - 存在“hw:cpu_threads”并取值为“2”。
  --server.data_volumes.[N].cluster_id
    optional    string    body    云服务器数据盘对应的存储池的ID。
  --server.data_volumes.[N].cluster_type
    optional    string    body    云服务器数据盘对应的磁盘存储类型。
    磁盘存储类型枚举值：
    DSS：专属存储类型
  --server.data_volumes.[N].data_image_id
    optional    string    body    数据镜像的ID，UUID格式。
    
    如果使用数据盘镜像创建数据盘，则data_image_id为必选参数，且不支持使用metadata。
  --server.data_volumes.[N].delete_on_termination
    optional    boolean    body    数据盘随实例释放策略。
    
    true：数据盘随实例释放。
    false：数据盘不随实例释放。
    默认值：false。
  --server.data_volumes.[N].extendparam.resourceSpecCode
    optional    string    body    磁盘产品资源规格编码，如SATA，SAS和SSD。
    
    > 说明：
    > 
    > 废弃字段。
  --server.data_volumes.[N].extendparam.resourceType
    optional    string    body    磁盘产品资源类型。
    
    > 说明：
    > 
    > 废弃字段。
  --server.data_volumes.[N].extendparam.snapshotId
    optional    string    body    整机镜像中自带的原始数据盘（简称“原数据盘”）所对应的快照ID或原始数据盘ID。
    
    使用场景：
    
    使用整机镜像创建云服务器，并且选择的整机镜像自带1个或者多个数据盘。
    
    用途：
    
    使用整机镜像创建云服务器时，系统会自动恢复整机镜像中自带数据盘（如果有）的数据，但是磁盘类型将被恢复为默认属性：普通I/O、VBD、非共享盘。此时，您可以通过snapshotID，修改指定原数据盘恢复后的磁盘类型。
    
    > 说明：
    > 
    > 建议对每块原数据盘都指定snapshotID，否则，未指定的原数据盘将按默认属性进行创建。
    > 如需修改磁盘大小，修改后的磁盘大小需大于等于原数据盘大小。否则，会影响原数据盘的数据恢复。
    
    实现原理：
    
    snapshotId是整机镜像自带原始数据盘的唯一标识，通过snapshotId可以获取原数据盘的磁盘信息，从而恢复数据盘数据。
    
    快照ID的获取方法：
    
    登录管理控制台，打开"云硬盘 > 快照"页面，根据原始数据盘的磁盘名称找到对应的快照ID。
  --server.data_volumes.[N].hw:passthrough
    optional    boolean    body    数据卷是否使用SCSI锁。
    
    - true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    - false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    - 该字段不存在时，云硬盘默认为VBD类型。
    
    > 说明：
    > 
    > 此参数为boolean类型，若传入非boolean类型字符，程序将按照【false】方式处理。
  --server.data_volumes.[N].iops
    optional    integer    body    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    
    说明：
    1、了解GPSSD2、ESSD2类型的iops大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
    2、只支持按需计费。
  --server.data_volumes.[N].metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    
    > 说明：
    
    - 请参考[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)，通过HTTPS请求获取密钥ID。
  --server.data_volumes.[N].metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --server.data_volumes.[N].multiattach
    optional    boolean    body    创建共享磁盘的信息。
    
    - true：创建的磁盘为共享盘。
    - false：创建的磁盘为普通云硬盘。
    
    > 说明：
    > 
    > shareable当前为废弃字段，如果确实需要同时使用shareable字段和multiattach字段，此时，请确保两个字段的参数值相同。当不指定该字段时，系统默认创建普通云硬盘。
  --server.data_volumes.[N].shareable
    optional    boolean    body    是否为共享磁盘。true为共享盘，false为普通云硬盘。
    
    > 说明：
    > 
    > 该字段已废弃，请使用multiattach。
  --server.data_volumes.[N].size
    optional    integer    body    数据盘大小，容量单位为GB，输入大小范围为[10,32768]。
  --server.data_volumes.[N].throughput
    optional    integer    body    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云盘时必填，其他类型不能设置。
    
    说明：
    1、了解GPSSD2类型的吞吐量大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
    2、只支持按需计费。
  --server.data_volumes.[N].volumetype
    optional    string    body    云服务器数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。 
    
    - SATA：普通IO磁盘类型。 
    - SAS：高IO磁盘类型。 
    - SSD：超高IO磁盘类型。 
    - GPSSD：为通用型SSD磁盘类型。 
    - co-p1：高IO (性能优化Ⅰ型)。 
    - uh-l1：超高IO (时延优化)。 
    - ESSD：为极速IO磁盘类型。 
    - GPSSD2：通用型SSD V2磁盘类型。 
    - ESSD2：极速型SSD V2磁盘类型。 
    
    > 说明：
    > 
    > 对于HANA云服务器、HL1型云服务器、HL2型云服务器，需使用co-p1和uh-l1两种磁盘类型。对于其他类型的云服务器，不能使用co-p1和uh-l1两种磁盘类型。 
    了解不同磁盘类型的详细信息，请参见 [磁盘类型及性能介绍](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。 
    获取region可用的卷类型，请参见[查询云硬盘类型列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=EVS&api=CinderListVolumeTypes)
  --server.description
    optional    string    body    云服务器描述信息，默认为空字符串。
    
    - 长度最多允许85个字符。
    - 不能包含“<” 和 “>”。
  --server.enclave_options.enabled
    optional    boolean    body    -
  --server.extendparam.CB_CSBS_BACKUP
    optional    string    body    云备份策略和云备份存储库详情，取值包含：备份策略ID和云备份存储库ID。
  --server.extendparam.chargingMode
    optional    string    body    计费模式。
    
    功能说明：付费方式
    
    取值范围：
    
    - prePaid-预付费，即包年包月；
    - postPaid-后付费，即按需付费；
    - 默认值是postPaid
    
    > 说明：
    > 
    > 当chargingMode为prePaid（即创建包年包月付费的云服务器），且使用SSH秘钥方式登录云服务器时，metadata 中的 op_svc_userid 字段为必选字段。
  --server.extendparam.diskPrior
    optional    string    body    是否支持先创建卷，再创建虚拟机。
    
    “true”：配置该功能
    “false”：不配置该功能
  --server.extendparam.enterprise_project_id
    optional    string    body    企业项目ID。
    
    > 说明：
    > 
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
    > 
    > 该字段不传（或传为字符串“0”），则将资源绑定给默认企业项目。
  --server.extendparam.interruption_policy
    optional    string    body    竞价实例中断策略，当前支持immediate。
    
    - 当interruption_policy=immediate时表示释放策略为立即释放。
  --server.extendparam.isAutoPay
    optional    string    body    下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付。
    
    - “true”：是（自动支付）
    - “false”：否（需要客户手动支付）
    
    > 说明：
    > 
    > chargingMode为prePaid时生效，不传该字段时默认为客户手动支付。
  --server.extendparam.isAutoRenew
    optional    string    body    是否自动续订。
    
    - “true”：自动续订
    - “false”：不自动续订
    
    > 说明：
    > 
    > chargingMode为prePaid时生效，不传该字段时默认为不自动续订。
  --server.extendparam.marketType
    optional    string    body    创建竞价实例时，需指定该参数的值为“spot”。
    
    > 说明：
    > 
    > 当chargingMode=postPaid且marketType=spot时，此参数生效。
  --server.extendparam.periodNum
    optional    integer    body    订购周期数。
    
    取值范围：
    
    - periodType=month（周期类型为月）时，取值为[1，9]；
    - periodType=year（周期类型为年）时，取值为[1，3]；
    
    > 说明：
    > 
    > chargingMode为prePaid时生效且为必选值。
    > 
    > periodNum为正整数。
  --server.extendparam.periodType
    optional    string    body    订购周期类型。
    
    取值范围：
    
    - month-月
    - year-年
    
    > 说明：
    > 
    > chargingMode为prePaid时生效且为必选值。
  --server.extendparam.regionID
    optional    string    body    云服务器所在区域ID。
    
    请参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)获取。
  --server.extendparam.spotPrice
    optional    string    body    用户愿意为竞价实例每小时支付的最高价格。
    
    > 说明：
    > 
    > 仅chargingMode=postPaid且marketType=spot时，该参数设置后生效。
    > 
    > 当chargingMode=postPaid且marketType=spot时，如果不传递spotPrice或者传递一个空字符串，默认使用按需购买的价格作为竞价。
  --server.extendparam.spot_duration_count
    optional    integer    body    表示购买的“竞价实例时长”的个数。
    
    - 仅spot_duration_hours>0 时该字段有效。
    - spot_duration_hours小于6时，spot_duration_count值必须为1。
    - spot_duration_hours等于6时，spot_duration_count大于等于1。
    
    spot_duration_count的最大值由预测系统给出可以从flavor的extra_specs的cond:spot_block:operation:longest_duration_count字段中查询。
  --server.extendparam.spot_duration_hours
    optional    integer    body    购买的竞价实例时长。
    
    - 仅interruption_policy=immediate 时该字段有效 。
    - spot_duration_hours大于0。最大值由预测系统给出可以从flavor的extra_specs的cond:spot_block:operation:longest_duration_hours字段中查询。
  --server.extendparam.support_auto_recovery
    optional    boolean    body    是否配置弹性云服务器自动恢复的功能。
    
    - “true”：配置该功能
    - “false”：不配置该功能
    
    > 说明：
    > 
    > 此参数为boolean类型，若传入非boolean类型字符，程序将按照【“false”：不配置该功能】方式处理。
    > 
    > 当marketType为spot时，不支持该功能。
  --server.isAutoRename
    optional    boolean    body    当批量创建弹性云服务器时，云服务器名称是否允许重名，当count大于1的时候该参数生效。默认为True。
    
    - True，表示允许重名。
    - False，表示不允许重名。
  --server.key_name
    optional    string    body    如果需要使用SSH密钥方式登录云服务器，请指定已创建密钥的名称。
    
    密钥可以通过密钥创建接口进行创建（请参见[创建和导入SSH密钥](https://support.huaweicloud.com/api-dew/CreateKeypair.html)），或使用SSH密钥查询接口查询已有的密钥（请参见[查询SSH密钥列表](https://support.huaweicloud.com/api-dew/ListKeypairs.html) ）。
  --server.metadata.{*}
    optional    string    body    用户自定义字段键值对。
    
    > 说明：
    > 
    > - 最多可注入10对键值（Key/Value）。
    > - 主键（Key）只能由大写字母（A-Z）、小写字母（a-z）、数字（0-9）、中划线（-）、下划线（_）、冒号（:）和小数点（.）组成，长度为[1-255]个字符。
    > - 值（value）最大长度为255个字符。
    
    系统预留字段
    
    1. op_svc_userid : 用户ID     
    当extendparam结构中的chargingMode为prePaid（即创建包年包月付费的云服务器），且使用SSH秘钥方式登录云服务器时，该字段为必选字段。
    
    2. agency_name  :  委托的名称  
    委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为弹性云服务器提供访问云服务的临时凭证。
    
    > 说明：
    > 
    > 委托获取、更新请参考如下步骤：
    > 
    > 1. 使用IAM服务提供的[查询委托列表](https://support.huaweicloud.com/api-iam/zh-cn_topic_0079467614.html)接口，获取有效可用的委托名称。
    > 2. 使用[更新云服务器元数](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0025560298.html)据接口，更新metadata中agency_name字段为新的委托名称。
  --server.metadata_options.http_endpoint
    optional    string    body    是否禁用IMDS服务。
  --server.metadata_options.http_tokens
    optional    string    body    是否要求携带token。
  --server.nics.[N].allowed_address_pairs.[N].ip_address
    optional    string    body    IP地址
    不支持0.0.0.0/0
    如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
  --server.nics.[N].allowed_address_pairs.[N].mac_address
    optional    string    body    MAC地址
  --server.nics.[N].efi_enable
    optional    boolean    body    使能网卡的efi能力，只支持从网卡，主网卡不支持。
  --server.nics.[N].ip_address
    optional    string    body    待创建云服务器网卡的IP地址，IPv4格式。
    
    约束：
    
    - 不填或空字符串，默认在子网（subnet）中自动分配一个未使用的IP作网卡的IP地址。
    - 若指定IP地址，该IP地址必须在子网（subnet）对应的网段内，且未被使用。
  --server.nics.[N].ipv6_bandwidth.id
    optional    string    body    绑定的共享带宽ID。
  --server.nics.[N].ipv6_enable
    optional    boolean    body    是否支持ipv6。
    
    取值为true时，标识此网卡支持ipv6。
  --server.nics.[N].port_id
    optional    string    body    网卡ID，UUID格式。 当该字段不为空时，表示挂载指定的网卡。port_id和subnet_id不能同时为空。
    网卡ID可以从虚拟私有云的“查询端口列表”章节查询到。
    约束：
    网卡状态必须为DOWN。
    网卡的vpcid必须和传入的vpcid一致。
    当port_id和subnet_id同时存在的时候，优先使用port_id。当选择port_id不为空时，代表此时使用的是弹性网卡，此时security_groups和ip_address等参数不生效。
  --server.nics.[N].subnet_id
    optional    string    body    待创建云服务器所在的子网信息，需要指定vpcid对应VPC下的子网ID，UUID格式。
    
    可以通过VPC服务 [查询子网](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=VPC&api=ListSubnets) 接口查询，该接口支持通过创建云服务器填写的vpcid进行过滤查询。
  --server.os:scheduler_hints.dedicated_host_id
    optional    string    body    专属主机的ID。
  --server.os:scheduler_hints.group
    optional    string    body    云服务器组ID，UUID格式。
    
    云服务器组的ID可以从控制台或者参考[查询云服务器组列表](https://support.huaweicloud.com/api-ecs/ecs_03_1402.html)获取。
  --server.os:scheduler_hints.tenancy
    optional    string    body    在指定的专属主机或者共享主机上创建弹性云服务器。参数值为shared或者dedicated。
  --server.publicip.delete_on_termination
    optional    boolean    body    弹性公网IP随实例释放策略。
    
    true：弹性公网IP随实例释放。
    false：弹性公网IP不随实例释放。
    默认值：false。
  --server.publicip.eip.bandwidth.chargemode
    optional    string    body    带宽的计费类型。
    
    - 未传该字段，表示按带宽计费。
    - 字段值为空，表示按带宽计费。
    - 字段值为“traffic”，表示按流量计费。
    - 字段为其它值，会导致创建云服务器失败。
    
    > 说明：
    > 
    > 如果share_type是WHOLE并且id有值，该参数会忽略。
  --server.publicip.eip.bandwidth.id
    optional    string    body    带宽ID，创建WHOLE类型带宽的弹性IP时可以指定之前的共享带宽创建。
    
    取值范围：WHOLE类型的带宽ID。
    
    > 说明：
    > 
    > 当创建WHOLE类型的带宽时，该字段必选。
  --server.publicip.eip.bandwidth.sharetype
    optional    string    body    带宽的共享类型。
    
    共享类型枚举：PER，表示独享。WHOLE，表示共享。
  --server.publicip.eip.bandwidth.size
    optional    integer    body    功能说明：带宽大小
    
    带宽（Mbit/s），取值范围为[1,2000]。
    
    调整带宽时的最小单位会根据带宽范围不同存在差异。
    
    - 小于等于300Mbit/s：默认最小单位为1Mbit/s。
    - 300Mbit/s~1000Mbit/s：默认最小单位为50Mbit/s。
    - 大于1000Mbit/s：默认最小单位为500Mbit/s。
    
    > 说明：
    > 
    > 如果share_type是PER，该参数必选项；如果share_type是WHOLE并且id有值，该参数会忽略。
  --server.publicip.eip.extendparam.chargingMode
    optional    string    body    公网IP的计费模式。
    
    取值范围：
    
    - prePaid-预付费，即包年包月；
    - postPaid-后付费，即按需付费；
    
    > 说明：
    > 
    > 如果bandwidth对象中share_type是WHOLE且id有值，弹性IP只能创建为按需付费的，故该参数传参“prePaid”无效。
  --server.publicip.eip.iptype
    optional    string    body    弹性IP地址类型。
    
    详情请参见“[申请弹性公网IP](https://support.huaweicloud.com/api-eip/eip_api_0001.html)”章节的“publicip”字段说明。
  --server.publicip.id
    optional    string    body    为待创建云服务器分配已有弹性IP时，分配的弹性IP的ID，UUID格式。
    
    约束：只能分配状态（status）为DOWN的弹性IP。
  --server.root_volume.cluster_id
    optional    string    body    云服务器数据盘对应的存储池的ID。
  --server.root_volume.cluster_type
    optional    string    body    云服务器系统盘对应的磁盘存储类型。
    磁盘存储类型枚举值：
    DSS：专属存储类型
  --server.root_volume.extendparam.resourceSpecCode
    optional    string    body    磁盘产品资源规格编码，如SATA，SAS和SSD。
    
    > 说明：
    > 
    > 废弃字段。
  --server.root_volume.extendparam.resourceType
    optional    string    body    磁盘产品资源类型。
    
    > 说明：
    > 
    > 废弃字段。
  --server.root_volume.extendparam.snapshotId
    optional    string    body    整机镜像中自带的原始数据盘（简称“原数据盘”）所对应的快照ID或原始数据盘ID。
    
    使用场景：
    
    使用整机镜像创建云服务器，并且选择的整机镜像自带1个或者多个数据盘。
    
    用途：
    
    使用整机镜像创建云服务器时，系统会自动恢复整机镜像中自带数据盘（如果有）的数据，但是磁盘类型将被恢复为默认属性：普通I/O、VBD、非共享盘。此时，您可以通过snapshotID，修改指定原数据盘恢复后的磁盘类型。
    
    > 说明：
    > 
    > - 建议对每块原数据盘都指定snapshotID，否则，未指定的原数据盘将按默认属性进行创建。
    > - 如需修改磁盘大小，修改后的磁盘大小需大于等于原数据盘大小。否则，会影响原数据盘的数据恢复。
    
    实现原理：
    
    snapshotId是整机镜像自带原始数据盘的唯一标识，通过snapshotId可以获取原数据盘的磁盘信息，从而恢复数据盘数据。
    
    快照ID的获取方法：
    
    登录管理控制台，打开"云硬盘 > 快照"页面，根据原始数据盘的磁盘名称找到对应的快照ID。
  --server.root_volume.hw:passthrough
    optional    boolean    body    使用SDI规格创建虚拟机时请关注该参数，如果该参数值为true，说明创建的为scsi类型的卷
    
    > 说明：
    > 
    > 此参数为boolean类型，若传入非boolean类型字符，程序将按照false方式处理。
  --server.root_volume.iops
    optional    integer    body    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    
    说明：
    1、了解GPSSD2、ESSD2类型的iops大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
    2、只支持按需计费。
  --server.root_volume.metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    
    > 说明：
    
    - 请参考[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)，通过HTTPS请求获取密钥ID。
  --server.root_volume.metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --server.root_volume.size
    optional    integer    body    系统盘大小，容量单位为GB， 输入大小范围为[1,1024]。
    
    约束：
    
    - 系统盘大小取值应不小于镜像支持的系统盘的最小值(镜像的min_disk属性)。
    - 若该参数没有指定或者指定为0时，系统盘大小默认取值为镜像中系统盘的最小值(镜像的min_disk属性)。
    
    > 说明：
    
    > 镜像系统盘的最小值(镜像的min_disk属性)可在控制台中点击镜像详情查看。或通过调用“查询镜像详情（OpenStack原生）”API获取，详细操作请参考[《镜像服务API参考》](https://support.huaweicloud.com/api-ims/ims_03_0702.html)中“查询镜像详情（OpenStack原生）”章节。
  --server.root_volume.throughput
    optional    integer    body    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云盘时必填，其他类型不能设置。
    
    说明：
    1、了解GPSSD2类型的吞吐量大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
    2、只支持按需计费。
  --server.security_groups.[N].id
    optional    string    body    可以为空，待创建云服务器的安全组，会对创建云服务器中配置的网卡生效。需要指定已有安全组的ID，UUID格式；若不传值，底层会按照空处理，不会创建安全组。
  --server.security_options.secure_boot_enabled
    optional    boolean    body    是否支持安全启动 true:支持安全启动 false:不支持安全启动 默认值：false
  --server.security_options.tpm_enabled
    optional    boolean    body    是否支持vtpm启动 true:支持vtpm启动 false:不支持vtpm启动 默认值：false
  --server.serial_console_options.enabled
    optional    boolean    body    -
  --server.server_tags.[N].key
    optional    string    body    键。
    
    最大长度36个unicode字符。key不能为空。不能包含非打印字符ASCII(0-31)，"=", "*",“<”,“>”,“\”,“,”,“|”,“/”。
    
    同一资源的key值不能重复。
  --server.server_tags.[N].value
    optional    string    body    值。
    
    每个值最大长度43个unicode字符，可以为空字符串。 不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”。
  --server.tags.[N]
    optional    array<string>    body    弹性云服务器的标签。
    
    标签的格式为“key.value”。其中，key的长度不超过36个字符，value的长度不超过43个字符。
    
    标签命名时，需满足如下要求：
    
    - 标签的key值只能包含大写字母（A~Z）、小写字母（a~z）、数字（0-9）、下划线（_）、中划线（-）以及中文字符。
    - 标签的value值只能包含大写字母（A~Z）、小写字母（a~z）、数字（0-9）、下划线（_）、中划线（-）、小数点（.）以及中文字符。
    
    > 说明：
    > 
    > 创建弹性云服务器时，一台弹性云服务器最多可以添加10个标签。
    > 公有云新增server_tags字段，该字段与tags字段功能相同，支持的key、value取值范围更广，建议使用server_tags字段。
  --server.user_data
    optional    string    body    创建云服务器过程中待注入用户数据。支持注入文本、文本文件或gzip文件。
    
    更多关于待注入用户数据的信息，请参见《弹性云服务器用户指南 》的“[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)”章节。
    
    约束：
    
    - 注入内容，需要进行base64格式编码。注入内容（编码之前的内容）最大长度32KB。
    - 创建密码方式鉴权的Linux弹性云服务器时，该字段可为root用户注入自定义初始化密码，具体注入密码的使用方法请参见背景信息（设置登录鉴权方式）。
    示例（base64编码前）：
    
    - Linux弹性云服务器
    
    ```
    #! /bin/bash
    echo user_test >> /home/user.txt
    ```
    
    - Windows弹性云服务器
    
    ```
    rem cmd
    echo 111 > c:\\aaa.tx
    ```
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS CreateServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS CreateServers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
        "spot_duration_hours": 1,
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
        "cluster_id": "157ee789-03ea-45b1-a698-76c926606666",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS CreateServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
  order_id
    string    订单号，创建包年包月的弹性云服务器时返回该参数。
  serverIds.[N]
    array<string>    云服务器ID列表。
    
    通过云服务器ID查询云服务器详情 ，若返回404 可能云服务器还在创建或者已经创建失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff8080816ed97546016ed9dfd7bc0001",
  "order_id": "CS191206142235XTG"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
