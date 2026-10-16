# ShowDesktopPoolDetail

指定桌面池Id查询详细信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktop-pools/{{pool_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    桌面池ID。
```

## 请求示例

```bash
hcloud Workspace ShowDesktopPoolDetail --cli-profile=profileName --project_id=value --pool_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    桌面池ID。
  name
    string    桌面池名称。
  type
    string    桌面池类型。DYNAMIC：动态池，STATIC：静态池。
  description
    string    桌面池描述。
  created_time
    string    创建时间，格式为：UTC格式，例如“2022-05-11T11:45:42.000Z”。
  charging_mode
    string    计费模式，0：包周期，1：按需。
  desktop_count
    integer    桌面池总桌面数量。
  desktop_used
    integer    桌面池绑定用户的桌面个数。
  availability_zone
    string    可用区。
  subnet_id
    string    子网ID（已废弃，多个仅取第一个）。
  subnet_ids.[N]
    array<string>    桌面池子网ID列表。
  product.product_id
    string    产品ID。
  product.flavor_id
    string    产品规格ID。
  product.type
    string    产品类型。
    
    - BASE：表示产品基础套餐，套餐镜像中不包括除操作系统之外的其他商业软件，私有镜像场景只能使用此类套餐。
  product.cpu
    string    CPU。
  product.memory
    string    内存。
  product.descriptions
    string    产品描述。
  product.charge_mode
    string    周期套餐标识，0表示包周期，1表示按需。
  product.architecture
    string    产品架构。
  product.is_gpu
    boolean    是否是GPU类型的规格。
  product.package_type
    string    套餐类型。
    - ultimate：尊享版
    - enterprise：企业版
    - general: 通用办公版
    - workstation: 云工作站
    - dedicated: 专属办公版
    - solver: 解算版
    - agile: 敏捷办公版
  product.system_disk_type
    string    系统盘类型。
  product.system_disk_size
    string    系统盘大小。
  product.contain_data_disk
    boolean    套餐计费是否包含了数据盘,off-不包含。
  product.resource_type
    string    资源类型。
  product.cloud_service_type
    string    云服务类型。
  product.volume_product_type
    string    磁盘产品类型。
  product.status
    string    默认在售状态，normal代表正常，sellout代表售空，abandon代表下线。
  image_id
    string    镜像ID。
  image_name
    string    镜像名称。
  image_os_type
    string    镜像OS类型。
  image_os_version
    string    镜像OS版本。
  image_os_platform
    string    镜像OS平台。
  image_product_code
    string    镜像的productCode（specCode）。
  image_cloud_service_type
    string    镜像的cloudServiceType
  image_resource_type
    string    镜像的resourceType。
  root_volume.id
    string    批量操作磁盘的磁盘集合id。
  root_volume.type
    string    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  root_volume.size
    integer    磁盘容量，单位GB。
  root_volume.iops
    integer    iops，云硬盘每秒进行读写的操作次数。
  root_volume.throughput
    integer    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  root_volume.resource_spec_code
    string    规格。
  root_volume.kms_id
    string    kms密钥Id
  data_volumes.[N].id
    string    批量操作磁盘的磁盘集合id。
  data_volumes.[N].type
    string    桌面数据盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。
    - SAS：高IO。
    - SSD：超高IO。
  data_volumes.[N].size
    integer    磁盘容量，单位GB。
  data_volumes.[N].iops
    integer    iops，云硬盘每秒进行读写的操作次数。
  data_volumes.[N].throughput
    integer    吞吐量，云硬盘每秒成功传送的数据量，即读取和写入的数据量。
  data_volumes.[N].resource_spec_code
    string    规格。
  data_volumes.[N].kms_id
    string    kms密钥Id
  security_groups.[N].id
    string    安全组ID。
  security_groups.[N].name
    string    安全组名称。
  disconnected_retention_period
    integer    动态池桌面断连多少分钟内，保留用户与桌面的绑定关系，超时后自动解绑。
  enable_autoscale
    boolean    桌面池是否开启弹性伸缩类型，为false则表示不开启弹性伸缩，为true则表示开启弹性伸缩。
  autoscale_policy.autoscale_type
    string    弹性伸缩类型，ACCESS_CREATED：接入时创建，AUTO_CREATED：弹性伸缩。
  autoscale_policy.max_auto_created
    integer    最大自动创建桌面数。
  autoscale_policy.min_idle
    integer    预留空闲桌面数。
  autoscale_policy.once_auto_created
    integer    一次自动创建桌面的数量(已弃用)。
  autoscale_policy.min_retention
    integer    最小桌面数。
  autoscale_policy.idle_retention_duration
    integer    空闲桌面保留时长（分钟）。
  autoscale_policy.auto_isolation_enable
    boolean    自动故障隔离开关。
  autoscale_policy.auto_isolation_max_num
    integer    自动隔离桌面数量上限，默认上限1000。
  user_reset_policy.enable
    boolean    开关
  user_reset_policy.reset_count_per_day
    integer    用户每天自动重试次数,重置次数每天0点刷新。
  status
    string    桌面池状态。
    - STEADY：稳态
    - TEMPORARY：临时态
    - EXIST_FROZEN：存在冻结桌面
    - UNKNOWN：未知态
  enterprise_project_id
    string    企业项目ID。
  in_maintenance_mode
    boolean    桌面池是否处于管理员维护模式。
  desktop_name_policy_id
    string    策略id，用于指定生成桌面名称策略。
  tags.[N].key
    string    标签的键，不能为空，最大长度128个unicode字符。标签的键可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格，不能以_sys_开头。
  tags.[N].value
    string    标签的值，最大长度43个unicode字符。标签的值可以包含任意语种字母、数字、空格和_.:=+-@，但首尾不能含有空格。
  ou_name
    string    OU名称
  vpc_id
    string    VPC ID。
  isolation_num
    integer    统计无法连接桌面数量。适用于桌面池详情查询。
  domain
    string    桌面池分配的域。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "autoscale_policy": {
    "autoscale_type": "AUTO_CREATED",
    "max_auto_created": 1,
    "min_idle": 10,
    "once_auto_created": 1
  },
  "availability_zone": "cn-north-7c",
  "charging_mode": "1",
  "created_time": "2025-05-22T09:48:47Z",
  "data_volumes": [
    {
      "id": "305d3c76-199f-4407-8d82-2a42d970595e",
      "size": 10,
      "type": "SAS"
    },
    {
      "id": "9969022b-557d-4c1e-b22f-e7736ebe30af",
      "size": 10,
      "type": "SAS"
    }
  ],
  "description": "",
  "desktop_count": 10,
  "desktop_name_policy_id": "TEST",
  "desktop_used": 5,
  "disconnected_retention_period": 0,
  "enable_autoscale": true,
  "enterprise_project_id": "0",
  "id": "1ad74b36-0de7-45fe-aed3-6cb047d69e99",
  "image_id": "cc3bbc0b-9441-461b-b80b-48c52f3aed08",
  "image_name": "WKS_WIN1064_UserImage",
  "image_os_platform": "Windows",
  "image_os_type": "Windows",
  "image_os_version": "Windows 10 64bit",
  "in_maintenance_mode": false,
  "name": "yay-test",
  "ou_name": "string",
  "product": {
    "architecture": "x86",
    "charge_mode": "1",
    "cloud_service_type": "hws.service.type.vdi",
    "contain_data_disk": false,
    "cpu": "2",
    "descriptions": "尊享办公|2核|4GB内存",
    "flavor_id": "c7.large.2",
    "memory": "4096",
    "package_type": "ultimate",
    "product_id": "workspace.x86.ultimate.large2",
    "resource_type": "hws.resource.type.workspace.desktop",
    "status": "normal",
    "system_disk_size": "140",
    "system_disk_type": "SAS",
    "type": "BASE",
    "volume_product_type": "workspace"
  },
  "root_volume": {
    "id": "651d3724-fa85-420a-ab5f-ff531629747f",
    "size": 80,
    "type": "SAS"
  },
  "security_groups": [],
  "status": "STEADY",
  "subnet_id": "7bf986f4-5ccf-87ko-93a4-1b1089ed53c3",
  "subnet_ids": [
    "7bf986f4-5ccf-87ko-93a4-1b1089ed53c3",
    "1dfda99e-115b-973f-af0c-e1ae9b82106f"
  ],
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "type": "STATIC",
  "vpc_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
