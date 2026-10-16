# ListDesktopPools

该接口用于查询桌面池列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --in_maintenance_mode
    optional    boolean    query    按照维护状态过滤。
  --limit
    optional    integer    query    用于分页查询，取值范围0-1000，默认值1000。
  --name
    optional    string    query    桌面池名称。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --type
    optional    string    query    桌面池类型，DYNAMIC：动态池，STATIC：静态池。
```

## 请求示例

1. 执行 `hcloud Workspace ListDesktopPools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListDesktopPools --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "in_maintenance_mode": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud Workspace ListDesktopPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  desktop_pools.[N].id
    string    桌面池ID。
  desktop_pools.[N].name
    string    桌面池名称。
  desktop_pools.[N].type
    string    桌面池类型。DYNAMIC：动态池，STATIC：静态池。
  desktop_pools.[N].description
    string    桌面池描述。
  desktop_pools.[N].created_time
    string    创建时间，格式为：UTC格式，例如“2022-05-11T11:45:42.000Z”。
  desktop_pools.[N].charging_mode
    string    计费模式，0：包周期，1：按需。
  desktop_pools.[N].desktop_count
    integer    桌面池总桌面数量。
  desktop_pools.[N].desktop_used
    integer    桌面池绑定用户的桌面个数。
  desktop_pools.[N].availability_zone
    string    可用区。
  desktop_pools.[N].subnet_id
    string    子网ID（已废弃，多个仅取第一个）。
  desktop_pools.[N].subnet_ids.[N]
    array<string>    桌面池子网ID列表。
  desktop_pools.[N].product.product_id
    string    产品ID。
  desktop_pools.[N].product.flavor_id
    string    产品规格ID。
  desktop_pools.[N].product.type
    string    产品类型。
    
    - BASE：表示产品基础套餐，套餐镜像中不包括除操作系统之外的其他商业软件，私有镜像场景只能使用此类套餐。
  desktop_pools.[N].product.cpu
    string    CPU。
  desktop_pools.[N].product.memory
    string    内存。
  desktop_pools.[N].product.descriptions
    string    产品描述。
  desktop_pools.[N].product.charge_mode
    string    周期套餐标识，0表示包周期，1表示按需。
  desktop_pools.[N].product.architecture
    string    产品架构。
  desktop_pools.[N].product.is_gpu
    boolean    是否是GPU类型的规格。
  desktop_pools.[N].product.package_type
    string    套餐类型。
    - ultimate：尊享版
    - enterprise：企业版
    - general: 通用办公版
    - workstation: 云工作站
    - dedicated: 专属办公版
    - solver: 解算版
    - agile: 敏捷办公版
  desktop_pools.[N].product.system_disk_type
    string    系统盘类型。
  desktop_pools.[N].product.system_disk_size
    string    系统盘大小。
  desktop_pools.[N].product.contain_data_disk
    boolean    套餐计费是否包含了数据盘,off-不包含。
  desktop_pools.[N].product.resource_type
    string    资源类型。
  desktop_pools.[N].product.cloud_service_type
    string    云服务类型。
  desktop_pools.[N].product.volume_product_type
    string    磁盘产品类型。
  desktop_pools.[N].product.status
    string    默认在售状态，normal代表正常，sellout代表售空，abandon代表下线。
  desktop_pools.[N].image_id
    string    镜像ID。
  desktop_pools.[N].image_name
    string    镜像名称。
  desktop_pools.[N].image_os_type
    string    镜像OS类型。
  desktop_pools.[N].image_os_version
    string    镜像OS版本。
  desktop_pools.[N].image_os_platform
    string    镜像OS平台。
  desktop_pools.[N].image_product_code
    string    镜像的productCode（specCode）。
  desktop_pools.[N].image_cloud_service_type
    string    镜像的cloudServiceType
  desktop_pools.[N].image_resource_type
    string    镜像的resourceType。
  desktop_pools.[N].root_volume.id
    string    批量操作磁盘的磁盘集合id。
  desktop_pools.[N].root_volume.type
    string    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  desktop_pools.[N].root_volume.size
    integer    磁盘容量，单位GB。
  desktop_pools.[N].root_volume.iops
    integer    iops，云硬盘每秒进行读写的操作次数。
  desktop_pools.[N].root_volume.throughput
    integer    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  desktop_pools.[N].root_volume.resource_spec_code
    string    规格。
  desktop_pools.[N].root_volume.kms_id
    string    kms密钥Id
  desktop_pools.[N].data_volumes.[N].id
    string    批量操作磁盘的磁盘集合id。
  desktop_pools.[N].data_volumes.[N].type
    string    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  desktop_pools.[N].data_volumes.[N].size
    integer    磁盘容量，单位GB。
  desktop_pools.[N].data_volumes.[N].iops
    integer    iops，云硬盘每秒进行读写的操作次数。
  desktop_pools.[N].data_volumes.[N].throughput
    integer    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  desktop_pools.[N].data_volumes.[N].resource_spec_code
    string    规格。
  desktop_pools.[N].data_volumes.[N].kms_id
    string    kms密钥Id
  desktop_pools.[N].security_groups.[N].id
    string    安全组ID。
  desktop_pools.[N].security_groups.[N].name
    string    安全组名称。
  desktop_pools.[N].disconnected_retention_period
    integer    动态池桌面断连多少分钟内，保留用户与桌面的绑定关系，超时后自动解绑。
  desktop_pools.[N].enable_autoscale
    boolean    桌面池是否开启弹性伸缩类型，为false则表示不开启弹性伸缩，为true则表示开启弹性伸缩。
  desktop_pools.[N].autoscale_policy.autoscale_type
    string    弹性伸缩类型，ACCESS_CREATED：接入时创建，AUTO_CREATED：弹性伸缩。
  desktop_pools.[N].autoscale_policy.max_auto_created
    integer    最大自动创建桌面数。
  desktop_pools.[N].autoscale_policy.min_idle
    integer    预留空闲桌面数。
  desktop_pools.[N].autoscale_policy.once_auto_created
    integer    一次自动创建桌面的数量(已弃用)。
  desktop_pools.[N].autoscale_policy.min_retention
    integer    最小桌面数。
  desktop_pools.[N].autoscale_policy.idle_retention_duration
    integer    空闲桌面保留时长（分钟）。
  desktop_pools.[N].autoscale_policy.auto_isolation_enable
    boolean    自动故障隔离开关。
  desktop_pools.[N].autoscale_policy.auto_isolation_max_num
    integer    自动隔离桌面数量上限，默认上限1000。
  desktop_pools.[N].user_reset_policy.enable
    boolean    开关
  desktop_pools.[N].user_reset_policy.reset_count_per_day
    integer    用户每天自动重试次数,重置次数每天0点刷新。
  desktop_pools.[N].status
    string    桌面池状态。
    - STEADY：稳态
    - TEMPORARY：临时态
    - EXIST_FROZEN：存在冻结桌面
    - UNKNOWN：未知态
  desktop_pools.[N].enterprise_project_id
    string    企业项目ID。
  desktop_pools.[N].in_maintenance_mode
    boolean    桌面池是否处于管理员维护模式。
  desktop_pools.[N].desktop_name_policy_id
    string    策略id，用于指定生成桌面名称策略。
  desktop_pools.[N].tags.[N].key
    string    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  desktop_pools.[N].tags.[N].value
    string    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  desktop_pools.[N].ou_name
    string    OU名称
  desktop_pools.[N].vpc_id
    string    VPC ID。
  desktop_pools.[N].isolation_num
    integer    统计无法连接桌面数量。适用于桌面池详情查询。
  desktop_pools.[N].domain
    string    桌面池分配的域。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktop_pools": [
    {
      "availability_zone": "cn-north-4a",
      "charging_mode": "1",
      "created_time": "2023-01-04T07:10:56.696Z",
      "data_volumes": [
        {
          "id": "1ac3c662-1c97-4309-abbf-cca3db9f05e2",
          "size": 10,
          "type": "SAS"
        }
      ],
      "description": "",
      "desktop_count": 1,
      "desktop_used": 0,
      "id": "ca689892-25f2-4c68-88cb-56be3565f3f5",
      "image_id": "97575518-50c9-45f1-85a1-884c6efeaec2",
      "image_name": "WKS_WIN1064_UserImage",
      "image_os_platform": "Windows",
      "image_os_type": "Windows",
      "image_os_version": "Windows 10 64bit",
      "name": "POOL1",
      "ou_name": "",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "尊享办公|2核|4GB内存。",
        "flavor_id": "s6.large.2",
        "is_gpu": false,
        "memory": "4096",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.large2",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "system_disk_size": "80",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "root_volume": {
        "id": "ce665b9f-1dd3-4698-893c-08e9b8f70ac5",
        "size": 80,
        "type": "SAS"
      },
      "subnet_id": "6bf585f4-5ccf-4e50-93a4-1b1069ed53c3",
      "subnet_ids": [
        "6bf585f4-5ccf-4e50-93a4-1b1069ed53c3"
      ],
      "tags": [],
      "type": "STATIC",
      "vpc_id": "fe30128b-9184-4b05-9395-b3dedb1a1d41"
    },
    {
      "availability_zone": "cn-north-4a",
      "charging_mode": "0",
      "created_time": "2023-01-04T07:10:53.554Z",
      "data_volumes": [
        {
          "id": "7wka9662-1c97-4309-ab0f-cca3db9f05e2",
          "size": 80,
          "type": "SAS"
        },
        {
          "id": "1ac3c662-9si8-4309-9wkp-cca3db9f2jwl",
          "size": 80,
          "type": "SAS"
        }
      ],
      "desktop_count": 2,
      "desktop_used": 1,
      "id": "2c2be3fb-0013-48d5-a081-0731f3473997",
      "name": "POOL2",
      "ou_name": "ouName",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "尊享办公|2核|4GB内存。",
        "flavor_id": "s6.large.2",
        "is_gpu": false,
        "memory": "4096",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.large2",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "sub_product_list": [],
        "system_disk_size": "80",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "root_volume": {
        "id": "lmo05b9f-28ok-4698-893c-9s0ij8f70ac5",
        "size": 80,
        "type": "SAS"
      },
      "subnet_id": "w9iks7f4-5ccf-4e50-93a4-1b10w9k853c3",
      "subnet_ids": [
        "w9iks7f4-5ccf-4e50-93a4-1b10w9k853c3",
        "27uw8k94-109l-w9sm-77s9-20wlw9k8009j"
      ],
      "tags": [
        {
          "key": "test",
          "value": "testValue"
        }
      ],
      "type": "DEDICATED",
      "vpc_id": "w7shb382-9184-w8ub-9395-126hw71a1d41"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
