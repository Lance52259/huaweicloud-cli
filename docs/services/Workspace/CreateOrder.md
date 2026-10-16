# CreateOrder

包周期资源（桌面、磁盘）下订单。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/periodic/subscribe/order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    body    订单类型，createDesktops：创建桌面，addVolumes：添加磁盘，rebuildDesktops：重建系统盘，createDesktopPool 创建桌面池，expandDesktopPool 扩容桌面池，applyDesktopsInternet：开通桌面EIP上网，createExclusiveHosts：创建专享主机，subscribeUserSharer：订购用户协同资源，ApplySubnetBandwidth：开通云办公带宽。
  --agency_urn
    optional    string    body    授权给Billing服务的委托URN。使用RAM共享密钥创建包周期云桌面或添加包周期磁盘时，需要传入该字段。
  --enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --extend_param.is_auto_pay
    optional    string    body    是否自动付款。true:自动支付; false：不自动支付;默认false。
  --resources.[N].add_volumes.desktop_id
    optional    string    body    桌面ID。
  --resources.[N].add_volumes.volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --resources.[N].add_volumes.volumes.[N].kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --resources.[N].add_volumes.volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --resources.[N].add_volumes.volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --resources.[N].add_volumes.volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
  --resources.[N].apply_desktops_internet.bandwidth_size
    optional    integer    body    带宽大小，单位Mbit/s。默认1Mbit/s~2000Mbit/s（具体范围以各区域配置为准，请参见控制台对应页面显示）。
  --resources.[N].apply_desktops_internet.count
    optional    integer    body    需要购买EIP的数量，当desktop_ids为空时需要填，兼容单独购买EIP场景。
  --resources.[N].apply_desktops_internet.desktop_ids.[N]
    optional    array<string>    body    需要开通上网功能的桌面id列表。
  --resources.[N].apply_desktops_internet.eip_charge_mode
    optional    string    body    eip带宽计费模式
    - TRAFFIC：按流量计费。
    - BANDWIDTH：按带宽计费。
  --resources.[N].apply_desktops_internet.eip_type
    optional    string    body    支持的类型请参考EIP服务支持的类型。可通过调用如下链接的接口查询，https://support.huaweicloud.com/api-eip/ShowPublicIpType.html。
  --resources.[N].apply_subnet_bandwidth.bandwidth_name
    optional    string    body    云办公带宽名称。
  --resources.[N].apply_subnet_bandwidth.bandwidth_size
    optional    integer    body    云办公带宽大小。
  --resources.[N].apply_subnet_bandwidth.charge_mode
    optional    string    body    计费模式
    - wks_bandwidth：按带宽计费，仅包周期支持。
    - free: 不计费，仅按需支持。
    - wks_traffic：按流量计费，仅按需支持。
  --resources.[N].apply_subnet_bandwidth.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --resources.[N].apply_subnet_bandwidth.subnet_id
    optional    string    body    子网id。
  --resources.[N].attach_desktops.desktop_name_policy_id
    optional    string    body    策略id，用于指定生成桌面名称策略，如果指定了桌面名称则优先使用指定的桌面名称。
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].domain
    optional    string    body    用户所属域。
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].type
    optional    string    body    对象类型，可选值为，默认值为USER：
    - USER：用户。
    - GROUP：用户组。
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].user_group
    optional    string    body    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].user_id
    optional    string    body    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  --resources.[N].attach_desktops.desktops.[N].attach_user_infos.[N].user_name
    optional    string    body    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
  --resources.[N].attach_desktops.desktops.[N].computer_name
    optional    string    body    桌面名，桌面名必须保证唯一。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）；以字母开头且不允许以中划线（-）结尾；长度范围为[1-15]。
  --resources.[N].attach_desktops.desktops.[N].desktop_id
    optional    string    body    待分配的桌面ID。
  --resources.[N].attach_desktops.desktops.[N].is_clear_data
    optional    boolean    body    该字段只有当解绑和绑定为同一个用户时生效。表示绑定时是否清理桌面数据，true：清理，false：不清理，默认值为true。
  --resources.[N].attach_desktops.desktops.[N].user_email
    optional    string    body    合法用户邮箱，桌面分配成功后系统会通过发送邮件的方式通知用户。
  --resources.[N].attach_desktops.desktops.[N].user_group
    optional    string    body    桌面用户所属的用户组,attach_user_infos为空时,必填,attach_user_infos优先级更高。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --resources.[N].attach_desktops.desktops.[N].user_id
    optional    string    body    用户id。
  --resources.[N].attach_desktops.desktops.[N].user_name
    optional    string    body    桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-32]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持32个字符。用户名不能与分配的机器名重名。 attach_user_infos为空时,必填,attach_user_infos优先级更高
  --resources.[N].attach_desktops.encrypt_type
    optional    string    body    加密类型。
    - KEEP：保持原有加密状态
    - UNENCRYPTED：不加密
    - ENCRYPTED：加密（需同步上传kms_id）
  --resources.[N].attach_desktops.image_id
    optional    string    body    模板ID，涉及变更镜像时需传（可选）。
  --resources.[N].attach_desktops.image_type
    optional    string    body    镜像类型，涉及变更镜像时需传（可选）。
  --resources.[N].attach_desktops.kms_id
    optional    string    body    密钥ID，encrypt_type为ENCRYPTED时必传。
  --resources.[N].create_desktop_pool.authorized_objects.[N].created_at
    optional    string    body    创建时间。
  --resources.[N].create_desktop_pool.authorized_objects.[N].domain
    optional    string    body    用户/用户组所属域名。
  --resources.[N].create_desktop_pool.authorized_objects.[N].object_id
    optional    string    body    用户/用户组id。
  --resources.[N].create_desktop_pool.authorized_objects.[N].object_name
    optional    string    body    用户/用户组名称。
  --resources.[N].create_desktop_pool.authorized_objects.[N].object_type
    optional    string    body    绑定对象类型枚举。
    
    - USER：用户
    - USER_GROUP：用户组
  --resources.[N].create_desktop_pool.authorized_objects.[N].user_group
    optional    string    body    桌面用户所属的用户权限组。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --resources.[N].create_desktop_pool.autoscale_policy.auto_isolation_enable
    optional    boolean    body    自动故障隔离开关。
  --resources.[N].create_desktop_pool.autoscale_policy.auto_isolation_max_num
    optional    integer    body    自动隔离桌面数量上限，默认上限1000。
  --resources.[N].create_desktop_pool.autoscale_policy.autoscale_type
    optional    string    body    弹性伸缩类型，ACCESS_CREATED：接入时创建，AUTO_CREATED：弹性伸缩。
  --resources.[N].create_desktop_pool.autoscale_policy.idle_retention_duration
    optional    integer    body    空闲桌面保留时长（分钟）。
  --resources.[N].create_desktop_pool.autoscale_policy.max_auto_created
    optional    integer    body    最大自动创建桌面数。
  --resources.[N].create_desktop_pool.autoscale_policy.min_idle
    optional    integer    body    预留空闲桌面数。
  --resources.[N].create_desktop_pool.autoscale_policy.min_retention
    optional    integer    body    最小桌面数。
  --resources.[N].create_desktop_pool.autoscale_policy.once_auto_created
    optional    integer    body    一次自动创建桌面的数量(已弃用)。
  --resources.[N].create_desktop_pool.availability_zone
    optional    string    body    可用分区。将桌面创建到指定的可用分区。
  --resources.[N].create_desktop_pool.data_volumes.[N].id
    optional    string    body    批量操作磁盘的磁盘集合id。
  --resources.[N].create_desktop_pool.data_volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --resources.[N].create_desktop_pool.data_volumes.[N].kms_id
    optional    string    body    kms密钥Id
  --resources.[N].create_desktop_pool.data_volumes.[N].resource_spec_code
    optional    string    body    规格。
  --resources.[N].create_desktop_pool.data_volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。
  --resources.[N].create_desktop_pool.data_volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --resources.[N].create_desktop_pool.data_volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  --resources.[N].create_desktop_pool.description
    optional    string    body    桌面池描述。
  --resources.[N].create_desktop_pool.desktop_name_policy_id
    optional    string    body    策略id，用于指定生成桌面名称策略。
  --resources.[N].create_desktop_pool.disconnected_retention_period
    optional    integer    body    动态池桌面断连多少分钟内，保留用户与桌面的绑定关系，超时后自动解绑。
  --resources.[N].create_desktop_pool.domain
    optional    string    body    桌面分配的域。
  --resources.[N].create_desktop_pool.enable_autoscale
    optional    boolean    body    桌面池是否开启弹性伸缩类型，为false则表示不开启弹性伸缩，为true则表示开启弹性伸缩。
  --resources.[N].create_desktop_pool.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --resources.[N].create_desktop_pool.flavor_id
    optional    string    body    产品规格ID。
  --resources.[N].create_desktop_pool.image_id
    optional    string    body    镜像ID，用于私有镜像创建桌面场景，配合product_id使用。
  --resources.[N].create_desktop_pool.image_type
    optional    string    body    镜像类型。默认值为private。
    
    - private：私有镜像。
    - gold：公共镜像。
  --resources.[N].create_desktop_pool.name
    optional    string    body    桌面池名称，桌面池名称必须保证唯一。桌面名称只允许输入中文、大写字母、小写字母、数字、中划线，长度范围为1~64。
  --resources.[N].create_desktop_pool.ou_name
    optional    string    body    OU名称，在对接AD时使用，需提前在AD中创建OU。
  --resources.[N].create_desktop_pool.product_id
    optional    string    body    套餐ID。
  --resources.[N].create_desktop_pool.root_volume.id
    optional    string    body    批量操作磁盘的磁盘集合id。
  --resources.[N].create_desktop_pool.root_volume.iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --resources.[N].create_desktop_pool.root_volume.kms_id
    optional    string    body    kms密钥Id
  --resources.[N].create_desktop_pool.root_volume.resource_spec_code
    optional    string    body    规格。
  --resources.[N].create_desktop_pool.root_volume.size
    optional    integer    body    磁盘容量，单位GB。
  --resources.[N].create_desktop_pool.root_volume.throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --resources.[N].create_desktop_pool.root_volume.type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  --resources.[N].create_desktop_pool.security_groups.[N].id
    optional    string    body    安全组ID。
  --resources.[N].create_desktop_pool.size
    optional    integer    body    桌面池大小：当前桌面池要创建多少台桌面。
  --resources.[N].create_desktop_pool.subnet_ids.[N]
    optional    array<string>    body    创建桌面使用的子网ID。
  --resources.[N].create_desktop_pool.tags.[N].key
    optional    string    body    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  --resources.[N].create_desktop_pool.tags.[N].value
    optional    string    body    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  --resources.[N].create_desktop_pool.type
    optional    string    body    桌面池类型，DYNAMIC：动态池，STATIC：静态池。
  --resources.[N].create_desktop_pool.user_reset_policy.enable
    optional    boolean    body    开关
  --resources.[N].create_desktop_pool.user_reset_policy.reset_count_per_day
    optional    integer    body    用户每天自动重试次数,重置次数每天0点刷新。
  --resources.[N].create_desktop_pool.vpc_id
    optional    string    body    创建桌面时的VPC ID。
  --resources.[N].create_desktops.apply_shared_vpc_dedicated_param.address
    optional    string    body    租户指定的共享Vpc专线地址。
  --resources.[N].create_desktops.apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    开通服务资源使用的可用分区，默认随机使用2个可用区。
  --resources.[N].create_desktops.apply_shared_vpc_dedicated_param.port
    optional    integer    body    租户指定共享Vpc专线地址端口。
  --resources.[N].create_desktops.availability_zone
    optional    string    body    可用分区。将桌面创建到指定的可用分区。
  --resources.[N].create_desktops.buy_type
    optional    string    body    console页面购买方式。默认值为custom。
    
    - speed：快速购买。
    - custom：自定义购买。
  --resources.[N].create_desktops.data_volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --resources.[N].create_desktops.data_volumes.[N].kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --resources.[N].create_desktops.data_volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --resources.[N].create_desktops.data_volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --resources.[N].create_desktops.data_volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
  --resources.[N].create_desktops.desktop_ips.[N]
    optional    array<string>    body    桌面指定分配的ip地址列表,最小为0，最大为100。
  --resources.[N].create_desktops.desktop_name
    optional    string    body    搭配size使用，当size为1时代表桌面名，位数1-15，当size大于1时代表桌面名前缀，位数：1-13。
  --resources.[N].create_desktops.desktop_name_policy_id
    optional    string    body    策略id，用于指定生成桌面名称策略，如果指定了桌面名称则优先使用指定的桌面名称。
  --resources.[N].create_desktops.desktop_type
    optional    string    body    云桌面类型。
    - DEDICATED：专属桌面，单用户。
    - SHARED: 多用户共享桌面。
  --resources.[N].create_desktops.desktops.[N].computer_name
    optional    string    body    桌面名，桌面名必须保证唯一。桌面名称只允许输入大写字母、小写字母、中文、数字、中划线，以字母或数字开头、不能以中划线结尾，长度范围为1~15(中文字符长度为2，数字及英文字符长度为1)。
  --resources.[N].create_desktops.desktops.[N].copy_volume_desktop_id
    optional    string    body    需要拷贝数据盘的桌面ID，如果指定了该参数，那么copy_volume_ids不能为空。
  --resources.[N].create_desktops.desktops.[N].copy_volume_ids.[N]
    optional    array<string>    body    需要拷贝数据盘桌面的磁盘ID列表，如果指定了该参数，copy_volume_desktop_id不能为空，且磁盘必须属于该桌面。
  --resources.[N].create_desktops.desktops.[N].desktop_name_prefix
    optional    string    body    桌面名称前缀，不指定"computer_name"时生效。
  --resources.[N].create_desktops.desktops.[N].domain
    optional    string    body    用户所属域。
  --resources.[N].create_desktops.desktops.[N].if_delete_old_desktop
    optional    boolean    body    是否删除按需旧桌面，值为true时，新发放桌面配置并拷贝磁盘后删除旧桌面
  --resources.[N].create_desktops.desktops.[N].os_host_name
    optional    string    body    系统计算机名。
  --resources.[N].create_desktops.desktops.[N].user_email
    optional    string    body    合法用户邮箱，桌面创建成功后系统会通过发送邮件的方式通知用户。
  --resources.[N].create_desktops.desktops.[N].user_group
    optional    string    body    桌面用户所属的用户组。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  --resources.[N].create_desktops.desktops.[N].user_name
    optional    string    body    桌面所属的用户，当桌面创建成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-32]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持32个字符。
  --resources.[N].create_desktops.desktops.[N].user_phone
    optional    string    body    合法用户手机号。
  --resources.[N].create_desktops.domain
    optional    string    body    桌面分配的域。
  --resources.[N].create_desktops.eip.bandwidth_size
    optional    integer    body    带宽大小。
  --resources.[N].create_desktops.eip.charge_mode
    optional    string    body    eip带宽计费模式
    - TRAFFIC：按流量计费。
    - BANDWIDTH：按带宽计费。
  --resources.[N].create_desktops.eip.id
    optional    string    body    桌面绑定的EIP的id，有值时优先绑定EIP。
  --resources.[N].create_desktops.eip.type
    optional    string    body    EIP的类型。
  --resources.[N].create_desktops.email_notification
    optional    boolean    body    创建成功后是否发送邮件通知桌面用户，默认为true。
  --resources.[N].create_desktops.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --resources.[N].create_desktops.hour_package_offering_id
    optional    string    body    桌面小时包offeringID。
  --resources.[N].create_desktops.hour_package_product_id
    optional    string    body    桌面小时包套餐ID。
  --resources.[N].create_desktops.if_mount_old_desktop_disk
    optional    boolean    body    是否在发放新桌面时，挂载旧桌面磁盘为数据盘
  --resources.[N].create_desktops.image_id
    optional    string    body    镜像ID，用于私有镜像创建桌面场景，配合product_id使用。
  --resources.[N].create_desktops.image_type
    optional    string    body    镜像类型。默认值为private。
    
    - private：私有镜像。
    - gold：公共镜像。
  --resources.[N].create_desktops.nics.[N].subnet_id
    optional    string    body    网卡对应的子网ID。
  --resources.[N].create_desktops.ou_name
    optional    string    body    OU名称，在对接AD时使用，需提前在AD中创建OU。
  --resources.[N].create_desktops.product_id
    optional    string    body    套餐ID。
  --resources.[N].create_desktops.root_volume.iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --resources.[N].create_desktops.root_volume.kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --resources.[N].create_desktops.root_volume.size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --resources.[N].create_desktops.root_volume.throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --resources.[N].create_desktops.root_volume.type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
  --resources.[N].create_desktops.security_groups.[N].id
    optional    string    body    安全组ID。
  --resources.[N].create_desktops.size
    optional    integer    body    创建不分配用户的桌面的个数，和desktops不能同时生效，搭配desktop_name使用。
  --resources.[N].create_desktops.tags.[N].key
    optional    string    body    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  --resources.[N].create_desktops.tags.[N].value
    optional    string    body    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  --resources.[N].create_exclusive_hosts.apply_desktop_quantity
    optional    integer    body    追加桌面数量。
  --resources.[N].create_exclusive_hosts.availability_zone
    optional    string    body    可用分区。
  --resources.[N].create_exclusive_hosts.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --resources.[N].create_exclusive_hosts.image_volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --resources.[N].create_exclusive_hosts.image_volumes.[N].kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --resources.[N].create_exclusive_hosts.image_volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --resources.[N].create_exclusive_hosts.image_volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --resources.[N].create_exclusive_hosts.image_volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].iops
    optional    integer    body    iops，云硬盘每秒进行读写的操作次数。
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].kms_id
    optional    string    body    kms密钥id，对创建的磁盘进行加密。
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].size
    optional    integer    body    磁盘容量，单位GB。系统盘大小范围[80-32760]，数据盘范围[10-32760]，大小为10的倍数。
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].throughput
    optional    integer    body    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  --resources.[N].create_exclusive_hosts.memory_volumes.[N].type
    optional    string    body    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    -SAS：高IO。
    -SSD：超高IO。
    -GPSSD：通用型SSD。
  --resources.[N].create_exclusive_hosts.name
    optional    string    body    名称。
  --resources.[N].create_exclusive_hosts.product_id
    optional    string    body    产品套餐ID。
  --resources.[N].create_exclusive_hosts.quantity
    optional    integer    body    购买数量。
  --resources.[N].create_exclusive_hosts.resize_exclusive_lites.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --resources.[N].create_exclusive_hosts.resize_exclusive_lites.new_quantity
    optional    integer    body    扩容后的桌面个数，单位为个/次。
  --resources.[N].create_exclusive_hosts.resize_exclusive_lites.product_id
    optional    string    body    产品套餐ID。
  --resources.[N].create_exclusive_hosts.subnet_id
    optional    string    body    子网id。
  --resources.[N].create_exclusive_hosts.vpc_id
    optional    string    body    vpc id。
  --resources.[N].expand_desktop_pool.pool_id
    optional    string    body    要扩容的桌面池ID。
  --resources.[N].expand_desktop_pool.size
    optional    integer    body    扩容桌面池的大小。
  --resources.[N].is_auto_renew
    optional    integer    body    是否自动续订。
  --resources.[N].period_num
    optional    integer    body    订购周期数。
  --resources.[N].period_type
    optional    integer    body    订购周期类型：2：月；3：年；4：包小时（仅限带宽加油包购买场景使用）5：绝对时间；（追加附属资源场景使用，比如主机上追加云硬盘）6：一次性（chargingMode=1 一次性计费场景使用），必填
  --resources.[N].rebuild_desktops.delay_time
    optional    integer    body    立即重建时给用户预留的保存数据的时间（单位：分钟）。
  --resources.[N].rebuild_desktops.desktop_ids.[N]
    optional    array<string>    body    计算机id列表。
  --resources.[N].rebuild_desktops.encrypt_type
    optional    string    body    加密类型。
    - KEEP：保持原有加密状态
    - UNENCRYPTED：不加密
    - ENCRYPTED：加密（需同步上传kms_id）
  --resources.[N].rebuild_desktops.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --resources.[N].rebuild_desktops.handle_type
    optional    string    body    处理类型
    - ONLY_FOR_EXPAND：仅对新扩容桌面生效
    - FOR_EXPAND_AND_IDLE：对新扩容桌面与空闲桌面生效
    - FOR_EXPAND_AND_ALL：对新扩容桌面与已有全部桌面生效
  --resources.[N].rebuild_desktops.image_id
    optional    string    body    模板ID。
  --resources.[N].rebuild_desktops.image_type
    optional    string    body    镜像类型
    - 公共镜像：gold
    - 私有镜像：private
    - 市场镜像：market
  --resources.[N].rebuild_desktops.kms_id
    optional    string    body    密钥ID，encrypt_type为ENCRYPTED时必传。
  --resources.[N].rebuild_desktops.message
    optional    string    body    下发重建系统盘任务时，给用户发送的提示信息。
  --resources.[N].rebuild_desktops.order_id
    optional    string    body    订单ID，包周期桌面重建系统盘，涉及收费镜像时需传。
  --resources.[N].rebuild_desktops.os_type
    optional    string    body    os类型。
  --resources.[N].resize_exclusive_lites.enterprise_project_id
    optional    string    body    企业项目ID，默认"0。"
  --resources.[N].resize_exclusive_lites.new_quantity
    optional    integer    body    扩容后的桌面个数，单位为个/次。
  --resources.[N].resize_exclusive_lites.product_id
    optional    string    body    产品套餐ID。
  --resources.[N].subscribe_user_sharer.user_sharer_sku
    optional    string    body    用户协同资源SKU码。
  --resources.[N].subscribe_user_sharer.users.[N].user_id
    optional    string    body    用户id。
  --resources.[N].subscribe_user_sharer.users.[N].user_name
    optional    string    body    用户名称。
```

## 请求示例

1. 执行 `hcloud Workspace CreateOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_urn": "value",
    "enterprise_project_id": "value",
    "extend_param": {
      "is_auto_pay": "value"
    },
    "resources": [
      {
        "add_volumes": {
          "desktop_id": "value",
          "volumes": [
            {
              "iops": 1,
              "kms_id": "value",
              "size": 1,
              "throughput": 1,
              "type": "value"
            }
          ]
        },
        "apply_desktops_internet": {
          "bandwidth_size": 1,
          "count": 1,
          "desktop_ids": [
            {}
          ],
          "eip_charge_mode": "value",
          "eip_type": "value"
        },
        "apply_subnet_bandwidth": {
          "bandwidth_name": "value",
          "bandwidth_size": 1,
          "charge_mode": "value",
          "enterprise_project_id": "value",
          "subnet_id": "value"
        },
        "attach_desktops": {
          "desktop_name_policy_id": "value",
          "desktops": [
            {
              "attach_user_infos": [
                {
                  "domain": "value",
                  "type": "value",
                  "user_group": "value",
                  "user_id": "value",
                  "user_name": "value"
                }
              ],
              "computer_name": "value",
              "desktop_id": "value",
              "is_clear_data": true,
              "user_email": "value",
              "user_group": "value",
              "user_id": "value",
              "user_name": "value"
            }
          ],
          "encrypt_type": "value",
          "image_id": "value",
          "image_type": "value",
          "kms_id": "value"
        },
        "create_desktop_pool": {
          "authorized_objects": [
            {
              "created_at": "value",
              "domain": "value",
              "object_id": "value",
              "object_name": "value",
              "object_type": "value",
              "user_group": "value"
            }
          ],
          "autoscale_policy": {
            "auto_isolation_enable": true,
            "auto_isolation_max_num": 1,
            "autoscale_type": "value",
            "idle_retention_duration": 1,
            "max_auto_created": 1,
            "min_idle": 1,
            "min_retention": 1,
            "once_auto_created": 1
          },
          "availability_zone": "value",
          "data_volumes": [
            {
              "id": "value",
              "iops": 1,
              "kms_id": "value",
              "resource_spec_code": "value",
              "size": 1,
              "throughput": 1,
              "type": "value"
            }
          ],
          "description": "value",
          "desktop_name_policy_id": "value",
          "disconnected_retention_period": 1,
          "domain": "value",
          "enable_autoscale": true,
          "enterprise_project_id": "value",
          "flavor_id": "value",
          "image_id": "value",
          "image_type": "value",
          "name": "value",
          "ou_name": "value",
          "product_id": "value",
          "root_volume": {
            "id": "value",
            "iops": 1,
            "kms_id": "value",
            "resource_spec_code": "value",
            "size": 1,
            "throughput": 1,
            "type": "value"
          },
          "security_groups": [
            {
              "id": "value"
            }
          ],
          "size": 1,
          "subnet_ids": [
            {}
          ],
          "tags": [
            {
              "key": "value",
              "value": "value"
            }
          ],
          "type": "value",
          "user_reset_policy": {
            "enable": true,
            "reset_count_per_day": 1
          },
          "vpc_id": "value"
        },
        "create_desktops": {
          "apply_shared_vpc_dedicated_param": {
            "address": "value",
            "availability_zone": [
              {}
            ],
            "port": 1
          },
          "availability_zone": "value",
          "buy_type": "value",
          "data_volumes": [
            {
              "iops": 1,
              "kms_id": "value",
              "size": 1,
              "throughput": 1,
              "type": "value"
            }
          ],
          "desktop_ips": [
            {}
          ],
          "desktop_name": "value",
          "desktop_name_policy_id": "value",
          "desktop_type": "value",
          "desktops": [
            {
              "computer_name": "value",
              "copy_volume_desktop_id": "value",
              "copy_volume_ids": [
                {}
              ],
              "desktop_name_prefix": "value",
              "domain": "value",
              "if_delete_old_desktop": true,
              "os_host_name": "value",
              "user_email": "value",
              "user_group": "value",
              "user_name": "value",
              "user_phone": "value"
            }
          ],
          "domain": "value",
          "eip": {
            "bandwidth_size": 1,
            "charge_mode": "value",
            "id": "value",
            "type": "value"
          },
          "email_notification": true,
          "enterprise_project_id": "value",
          "hour_package_offering_id": "value",
          "hour_package_product_id": "value",
          "if_mount_old_desktop_disk": true,
          "image_id": "value",
          "image_type": "value",
          "nics": [
            {
              "subnet_id": "value"
            }
          ],
          "ou_name": "value",
          "product_id": "value",
          "root_volume": {
            "iops": 1,
            "kms_id": "value",
            "size": 1,
            "throughput": 1,
            "type": "value"
          },
          "security_groups": [
            {
              "id": "value"
            }
          ],
          "size": 1,
          "tags": [
            {
              "key": "value",
              "value": "value"
            }
          ]
        },
        "create_exclusive_hosts": {
          "apply_desktop_quantity": 1,
          "availability_zone": "value",
          "enterprise_project_id": "value",
          "image_volumes": [
            {
              "iops": 1,
              "kms_id": "value",
              "size": 1,
              "throughput": 1,
              "type": "value"
            }
          ],
          "memory_volumes": [
            {
              "iops": 1,
              "kms_id": "value",
              "size": 1,
              "throughput": 1,
              "type": "value"
            }
          ],
          "name": "value",
          "product_id": "value",
          "quantity": 1,
          "resize_exclusive_lites": {
            "enterprise_project_id": "value",
            "new_quantity": 1,
            "product_id": "value"
          },
          "subnet_id": "value",
          "vpc_id": "value"
        },
        "expand_desktop_pool": {
          "pool_id": "value",
          "size": 1
        },
        "is_auto_renew": 1,
        "period_num": 1,
        "period_type": 1,
        "rebuild_desktops": {
          "delay_time": 1,
          "desktop_ids": [
            {}
          ],
          "encrypt_type": "value",
          "enterprise_project_id": "value",
          "handle_type": "value",
          "image_id": "value",
          "image_type": "value",
          "kms_id": "value",
          "message": "value",
          "order_id": "value",
          "os_type": "value"
        },
        "resize_exclusive_lites": {
          "enterprise_project_id": "value",
          "new_quantity": 1,
          "product_id": "value"
        },
        "subscribe_user_sharer": {
          "user_sharer_sku": "value",
          "users": [
            {
              "user_id": "value",
              "user_name": "value"
            }
          ]
        }
      }
    ],
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号，下单成功时返回订单ID。
  job_id
    string    任务id，下单成功时返回的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2108102036B2CAI"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
