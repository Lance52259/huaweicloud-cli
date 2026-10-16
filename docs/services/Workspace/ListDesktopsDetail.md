# ListDesktopsDetail

查询桌面详情信息列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_version
    optional    string    query    agent版本。
  --availability_zone
    optional    string    query    查询可用区。
  --charge_mode
    optional    string    query    计费模式，0：包周期，1：按需。
  --computer_name
    optional    string    query    桌面名。
  --computer_names
    optional    array<string>    query    桌面名列表
  --desktop_id
    optional    array<string>    query    桌面ID。
  --desktop_ip
    optional    string    query    桌面IP地址。
  --desktop_type
    optional    string    query    桌面类型，为空时查所有桌面。
    - DEDICATED：普通桌面，包括专享桌面、专属桌面等
    - POOLED：池桌面，即桌面池里的桌面
  --domain_status
    optional    integer    query    加域状态。|-
    1 正常。
    2 脱域。
    3 未上报。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --image_id
    optional    string    query    镜像ID。
  --in_maintenance_mode
    optional    boolean    query    按照维护模式过滤。
  --is_share_desktop
    optional    boolean    query    是否为协同桌面。
  --is_support_internet
    optional    boolean    query    是否支持上网。
  --limit
    optional    integer    query    用于分页查询，取值范围0-500，默认值500。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --pool_id
    optional    string    query    桌面池ID,多个桌面池ID用逗号隔开。
  --sort_field
    optional    string    query    排序字段名称，需要结合sort_type字段一起使用。
    - created 创建时间。
    - computer_name 桌面名称。
  --sort_type
    optional    string    query    排序类型，默认升序，需要结合sort_field字段一起使用。
    - ASC 升序。
    - DESC 降序。
  --status
    optional    string    query    桌面状态。
    
    - ACTIVE：运行中。
    - SHUTOFF：关机。
    - ERROR：异常。
    - HIBERNATED：休眠。
  --subnet_id
    optional    string    query    桌面的子网ID。
  --tag
    optional    string    query    桌面的标签。样例：
    
    - key1=value1。
    - key1=value1，key2=value2。
  --user_attached
    optional    boolean    query    是否分配了用户。
  --user_id
    optional    string    query    用户ID。
  --user_name
    optional    string    query    桌面所属用户，当传user_names时，本字段不生效。
  --user_names
    optional    array<string>    query    桌面所属用户，批量筛选，最多不超过100个用户。
  --without_any_tag
    optional    boolean    query    是否过滤不带标签的桌面，为true时只返回不带任何标签的桌面。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopsDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_version": "value",
    "availability_zone": "value",
    "charge_mode": "value",
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "desktop_id": [
      "value1"
    ],
    "desktop_ip": "value",
    "desktop_type": "value",
    "domain_status": 1,
    "enterprise_project_id": "value",
    "image_id": "value",
    "in_maintenance_mode": true,
    "is_share_desktop": true,
    "is_support_internet": true,
    "limit": 1,
    "offset": 1,
    "pool_id": "value",
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_attached": true,
    "user_id": "value",
    "user_name": "value",
    "user_names": [
      "value1"
    ],
    "without_any_tag": true
  }
}
```

```bash
hcloud Workspace ListDesktopsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktops.[N].desktop_id
    string    桌面ID。
  desktops.[N].computer_name
    string    桌面名。
  desktops.[N].os_host_name
    string    系统计算机名。
  desktops.[N].addresses.{*}.[N].addr
    string    IP地址信息。
  desktops.[N].addresses.{*}.[N].version
    string    IP地址类型，值为4或6，分别表示IPV4和IPV6。
  desktops.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址。
  desktops.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    IP地址分配方式。
    -fixed  私有IP地址。
    -floating 浮动IP地址。
  desktops.[N].ip_addresses.[N]
    array<string>    IP地址列表。
  desktops.[N].ipv4
    string    系统计算机IPV4。
  desktops.[N].ipv6
    string    系统计算机IPV6。
  desktops.[N].user_list.[N]
    array<string>    用户列表。
  desktops.[N].user_group_list.[N]
    array<string>    用户组列表。
  desktops.[N].desktop_type
    string    桌面类型。
    
    - DEDICATED：专属桌面。
    - SHARED: 多用户桌面
    - POOLED: 池桌面
  desktops.[N].metadata.{*}
    string    桌面元数据。
    
    
    - image_name 创建桌面的镜像名称。
    - image_cloud_service_type 镜像云服务类型。
    - image_resource_type 镜像资源类型。
    - image_spec_code 镜像规格编码。
    - image_bill_resource_id 镜像计费资源ID。
    - metering.image_id 镜像ID。
    - metering.resourcespeccode 桌面资源编码。
    - metering.resourcetype 桌面资源类型。
    - os_bit 操作系统位数：32或64。
    - os_type 操作系统类型：Linux、Windows或Others。
    - desktop_os_version 操作系统版本。
  desktops.[N].flavor.id
    string    桌面对应的规格ID。
  desktops.[N].flavor.links.[N].rel
    string    快捷链接标记名称。
  desktops.[N].flavor.links.[N].hrel
    string    对应快捷链接。
  desktops.[N].status
    string    桌面状态。
  desktops.[N].task_status
    string    任务状态。
    
    - scheduling：创建中，正在进行调度。
    - block_device_mapping：创建中，正在准备磁盘。
    - networking：创建中，正在准备网络。
    - spawning：创建中，正在内部创建。
    - rebooting：重启中。
    - reboot_pending：重启中，正在下发重启。
    - reboot_started：重启中，开始内部重启。
    - rebooting_hard：强制重启中。
    - reboot_pending_hard：强制重启中，正在下发重启。
    - reboot_started_hard：强制重启中，开始内部重启。
    - rebuilding：重建中。
    - rebuild_block_device_mapping：重建中，正在准备磁盘。
    - rebuild_spawning：重建中，正在内部重建。
    - migrating：热迁移中。
    - resize_prep：调整规格中，正在准备阶段。
    - resize_migrating：调整规格中，正在迁移阶段。
    - resize_migrated：调整规格中，已经完成迁移。
    - resize_finish：调整规格中，正在完成调整。
    - resize_reverting：调整规格中，正在回退调整。
    - powering-off：停止中。
    - powering-on：启动中。
    - deleting：删除中。
    - deleteFailed：删除失败。
    - updating: 更新中。
    - desktopNetworkChanging: 切换网络中。
  desktops.[N].domain_status
    integer    加域状态。|-
    1 正常。
    2 脱域。
    3 未上报。
  desktops.[N].in_maintenance_mode
    boolean    是否处于维护模式,true表示维护模式，false表示不处于维护模式。
  desktops.[N].created
    string    桌面创建时间。
  desktops.[N].security_groups.[N].id
    string    安全组ID。
  desktops.[N].security_groups.[N].name
    string    安全组名称。
  desktops.[N].login_status
    string    桌面的登录状态。
    
    - UNREGISTER：表示桌面未注册时的状态（桌面启动后，会自动注册）。关机后也会出现未注册的状态。
    - REGISTERED：表示桌面注册以后，等待用户连接的状态。
    - CONNECTED：表示用户已经成功登录，正在使用桌面。
    - DISCONNECTED：表示桌面与客户端断开会话后显示的状态，可能为关闭客户端窗口，或客户端与桌面网络断开引起。
  desktops.[N].user_name
    string    桌面所属用户。
  desktops.[N].attach_user_infos.[N].user_id
    string    当type字段为USER时，填写用户id；当type字段为GROUP时，填写用户组id，后端服务会校验组id是否存在；
  desktops.[N].attach_user_infos.[N].user_name
    string    桌面分配对象的名称，当type类型USER时填写用户名字；当type类型GROUP时填写用户组名称。
    - 当type类型USER时：桌面所属的用户，当桌面分配成功后此用户可以登录该桌面。只允许输入大写字母、小写字母、数字、中划线（-）和下划线（_）。域类型为LITE_AD时，使用小写字母或者大写字母开头，长度范围为[1-20]。当域类型为LOCAL_AD时，用户名可以使用小写字母或者大写字母或者数字开头，长度范围为[1-64]。Windows桌面用户最长支持20个字符，Linux桌面用户最长支持64个字符。后端服务会校验用户名是否存在，并且用户名不能与机器名重复。
    - 当type类型GROUP时：只能为中文、字母、数字及特殊符号-_。
  desktops.[N].attach_user_infos.[N].domain
    string    用户所属域。
  desktops.[N].attach_user_infos.[N].user_group
    string    桌面用户所属的用户组。
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  desktops.[N].attach_user_infos.[N].type
    string    对象类型，可选值为，默认值为USER：
    - USER：用户。
    - GROUP：用户组。
  desktops.[N].product_id
    string    产品ID。
  desktops.[N].share_resource_sku
    string    桌面协同资源SKU码。
  desktops.[N].root_volume.kms_id
    string    如果磁盘加密，传递的密钥。
  desktops.[N].root_volume.type
    string    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    - SAS：高IO。
    - SSD：超高IO。
  desktops.[N].root_volume.size
    integer    磁盘容量，单位GB。
  desktops.[N].root_volume.iops
    integer    iops，云硬盘每秒进行读写的操作次数。
  desktops.[N].root_volume.throughput
    integer    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  desktops.[N].root_volume.device
    string    挂载目录。
  desktops.[N].root_volume.id
    string    磁盘唯一标识ID。
  desktops.[N].root_volume.volume_id
    string    磁盘ID。
  desktops.[N].root_volume.bill_resource_id
    string    磁盘计费资源ID。
  desktops.[N].root_volume.desktop_pool_disk_id
    string    桌面池磁盘ID。
  desktops.[N].root_volume.create_time
    string    磁盘的创建时间。
  desktops.[N].root_volume.display_name
    string    磁盘名。
  desktops.[N].root_volume.resource_spec_code
    string    规格。
  desktops.[N].data_volumes.[N].kms_id
    string    如果磁盘加密，传递的密钥。
  desktops.[N].data_volumes.[N].type
    string    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    
    - SAS：高IO。
    - SSD：超高IO。
  desktops.[N].data_volumes.[N].size
    integer    磁盘容量，单位GB。
  desktops.[N].data_volumes.[N].iops
    integer    iops，云硬盘每秒进行读写的操作次数。
  desktops.[N].data_volumes.[N].throughput
    integer    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  desktops.[N].data_volumes.[N].device
    string    挂载目录。
  desktops.[N].data_volumes.[N].id
    string    磁盘唯一标识ID。
  desktops.[N].data_volumes.[N].volume_id
    string    磁盘ID。
  desktops.[N].data_volumes.[N].bill_resource_id
    string    磁盘计费资源ID。
  desktops.[N].data_volumes.[N].desktop_pool_disk_id
    string    桌面池磁盘ID。
  desktops.[N].data_volumes.[N].create_time
    string    磁盘的创建时间。
  desktops.[N].data_volumes.[N].display_name
    string    磁盘名。
  desktops.[N].data_volumes.[N].resource_spec_code
    string    规格。
  desktops.[N].user_group
    string    桌面用户所属的用户组。
    
    - sudo：Linux管理员组。
    - default：Linux默认用户组。
    - administrators：Windows管理员组。管理员拥有对该桌面的完全访问权，可以做任何需要的更改（禁用操作除外）。
    - users：Windows标准用户组。标准用户可以使用大多数软件，并可以更改不影响其他用户的系统设置。
  desktops.[N].availability_zone
    string    可用分区。
  desktops.[N].site_type
    string    站点类型。
  desktops.[N].site_name
    string    站点名字。
  desktops.[N].product.product_id
    string    产品ID。
  desktops.[N].product.flavor_id
    string    产品规格ID。
  desktops.[N].product.type
    string    产品类型。
    
    - BASE：表示产品基础套餐，套餐镜像中不包括除操作系统之外的其他商业软件，私有镜像场景只能使用此类套餐。
  desktops.[N].product.cpu
    string    CPU。
  desktops.[N].product.memory
    string    内存。
  desktops.[N].product.descriptions
    string    产品描述。
  desktops.[N].product.charge_mode
    string    周期套餐标识，0表示包周期，1表示按需。
  desktops.[N].product.architecture
    string    产品架构。
  desktops.[N].product.is_gpu
    boolean    是否是GPU类型的规格。
  desktops.[N].product.package_type
    string    套餐类型。
    - ultimate：尊享版
    - enterprise：企业版
    - general: 通用办公版
    - workstation: 云工作站
    - dedicated: 专属办公版
    - solver: 解算版
    - agile: 敏捷办公版
  desktops.[N].product.system_disk_type
    string    系统盘类型。
  desktops.[N].product.system_disk_size
    string    系统盘大小。
  desktops.[N].product.contain_data_disk
    boolean    套餐计费是否包含了数据盘,off-不包含。
  desktops.[N].product.resource_type
    string    资源类型。
  desktops.[N].product.cloud_service_type
    string    云服务类型。
  desktops.[N].product.volume_product_type
    string    磁盘产品类型。
  desktops.[N].product.status
    string    默认在售状态，normal代表正常，sellout代表售空，abandon代表下线。
  desktops.[N].ou_name
    string    创建桌面时加入的OU名称。
  desktops.[N].os_version
    string    操作系统版本号。
  desktops.[N].sid
    string    SID。
  desktops.[N].order_id
    string    包周期产品的订单ID。
  desktops.[N].tags.[N].key
    string    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  desktops.[N].tags.[N].value
    string    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  desktops.[N].is_support_internet
    boolean    是否开通互联网，true：已开通，false：未开通。
  desktops.[N].internet_mode
    string    上网方式。
    - NAT：表示NAT上网方式。
    - EIP：表示EIP上网方式。
    - BOTH：表示两种上网方式都支持。
  desktops.[N].internet_mode_list.[N]
    array<string>    桌面使用的上网方式列表。
    - NAT：表示NAT上网方式。
    - EIP：表示EIP上网方式。
  desktops.[N].is_attaching_eip
    boolean    桌面是否正在绑定EIP。
  desktops.[N].attach_state
    string    分配状态。
    - ATTACHED：已分配。
    - UNATTACH：未分配 表示未关联。
    - DEATTACHED：已解分配。
    - ATTACHING：分配中。
    - DEATTACHING：解分配中。
    - ATTACHFAIL：分配失败。
    - DEATTACHFAIL：解分配失败。
    - WAITING：等待被分配中,描述从批量分配（解分配）下发到转入分配（解分配）的中间状态 同时方便单个关联流程的状态独立性。
    - ATTACH_FAIL_CAN_ATTACH_AGAIN：分配失败,还可以再关联。
    - DEATTACH_FAIL_CAN_DEATTACH_AGAIN：解分配失败,还可以再解分配。
  desktops.[N].enterprise_project_id
    string    企业项目ID。
  desktops.[N].subnet_id
    string    桌面的子网ID。
  desktops.[N].bill_resource_id
    string    桌面计费资源ID。
  desktops.[N].process
    integer    桌面任务进度， 取值范围0-100以及null，null表示该桌面无任务，0-100表明该任务进度的百分比。
  desktops.[N].root_resource_id
    string    整机实例根资源ID。
  desktops.[N].hour_package_info.root_order_id
    string    小时包根订单ID。
  desktops.[N].hour_package_info.package_resource_id
    string    小时包资源ID。
  desktops.[N].hour_package_info.package_instance_id
    string    小时包实例ID。
  desktops.[N].hour_package_info.package_spec_code
    string    小时包specCode。
  desktops.[N].hour_package_info.combined_product_type_code
    string    组合商品resourceTypeCode。
  desktops.[N].hour_package_info.use_up_policy
    string    小时包用完策略：SHUTDOWN_OR_HIBERNATE：自动关机/休眠；PAY_PER_USE：自动按需计费。
  desktops.[N].hour_package_info.package_duration
    integer    小时包总时长。
  desktops.[N].hour_package_info.use_duration
    integer    小时包已用时长。
  desktops.[N].is_freeze
    boolean    是否冻结
  desktops.[N].isolated
    boolean    动态池桌面隔离状态，false表示未隔离，true表示已隔离。
  desktops.[N].domain
    string    桌面分配的域。
  desktops.[N].agent_version
    string    agent版本。
  total_count
    integer    桌面总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktops": [
    {
      "addresses": {
        "016842ec-3d5e-41bd-8ef6-6b34acbec67e": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:98:4a:ed",
            "OS-EXT-IPS:type": "fixed",
            "addr": "172.26.204.111",
            "version": "4"
          }
        ],
        "3596ca3f-0ea0-48ff-8010-3c87e72d9726": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:36:b9:a8",
            "OS-EXT-IPS:type": "fixed",
            "addr": "172.16.147.130",
            "version": "4"
          }
        ]
      },
      "agent_version": "26.3.0.0",
      "attach_state": "UNATTACH",
      "availability_zone": "cn-north-7b",
      "bill_resource_id": "cb783682-323a-43fa-9f70-3e87eeed5524",
      "computer_name": "tkms-test",
      "created": "2025-05-23T08:18:18.920Z",
      "data_volumes": [
        {
          "bill_resource_id": "fe83ce9c-1556-41e3-a0c5-c9f978a3e0e8",
          "create_time": "2025-05-23T08:18:09.220Z",
          "device": "/dev/vdb",
          "display_name": "tkms-test-volume-0001",
          "id": "7602c15137ae11f0ade6fa163e5a5e29",
          "resource_spec_code": "workspace.volume.high",
          "size": 10,
          "type": "SAS",
          "volume_id": "fe83ce9c-1556-41e3-a0c5-c9f978a3e0e8"
        }
      ],
      "desktop_id": "cb783682-323a-43fa-9f70-3e87eeed5524",
      "desktop_type": "DEDICATED",
      "enterprise_project_id": "0",
      "flavor": {
        "id": "p1.2xlarge.8",
        "links": []
      },
      "in_maintenance_mode": false,
      "internet_mode_list": [
        "EIP"
      ],
      "ip_addresses": [
        "172.16.147.130",
        "172.26.204.111"
      ],
      "ipv4": "172.16.147.130",
      "ipv6": "",
      "is_attaching_eip": false,
      "is_support_internet": true,
      "login_status": "REGISTERED",
      "metadata": {
        "charging_mode": "0",
        "desktop_os_version": "Version2009(OS Build 19041.1288)",
        "image_bill_resource_id": "cb783682-323a-43fa-9f70-3e87eeed5524.workspace",
        "image_cloud_service_type": "hws.service.type.marketplace",
        "image_name": "WKS_WIN1064_UserImage",
        "image_resource_type": "hws.resource.type.marketplace",
        "image_spec_code": "07d70afd-968b-4d2e-aa06-0afb30eacbca",
        "metering.image_id": "cc3bbc0b-9441-461b-b80b-48c52f3aed08",
        "metering.resourcespeccode": "p1.2xlarge.8.win",
        "metering.resourcetype": "1",
        "os_bit": "64",
        "os_type": "Windows"
      },
      "os_host_name": "tkms-test",
      "os_version": "Version2009(OS Build 19041.1288)",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "8",
        "descriptions": "尊享办公|8核|32GB内存",
        "flavor_id": "p1.2xlarge.8",
        "is_gpu": false,
        "memory": "32768",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.2xlarge4",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "system_disk_size": "140",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "product_id": "workspace.x86.ultimate.2xlarge4",
      "root_volume": {
        "bill_resource_id": "01643d58-af97-46f8-86c5-5c04cc2f23b4",
        "create_time": "2025-05-23T08:18:09.213Z",
        "device": "/dev/vda",
        "display_name": "tkms-test-volume-0000",
        "id": "76019ba137ae11f0ade6fa163e5a5e29",
        "resource_spec_code": "workspace.volume.high",
        "size": 80,
        "type": "SAS",
        "volume_id": "01643d58-af97-46f8-86c5-5c04cc2f23b4"
      },
      "sid": "103fd06b-0b51-4a38-b322-ef48bf3010c6",
      "site_name": "华为云中心站",
      "site_type": "CENTER",
      "status": "ACTIVE",
      "subnet_id": "c7f30df4-f3ac-4807-9599-18950b05455f",
      "tags": [],
      "task_status": "",
      "user_group_list": [],
      "user_list": []
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
