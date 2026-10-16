# ShowServerGroup

查询指定的服务器组。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-server-groups/{{server_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    path    服务器组唯一标识。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowServerGroup --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    服务器组的唯一标识。
  name
    string    服务器组名称。
  description
    string    服务器组描述。
  image_id
    string    服务器组关联的镜像ID，用于创建对应组下的云服务器。
  os_type
    string    系统类型，当前仅支持Windows。
    * `Linux` -
    * `Windows` -
    * `Other` -
  product_id
    string    产品id。
  subnet_id
    string    网卡对应的子网ID。
  system_disk_type
    string    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
  system_disk_size
    integer    磁盘容量，单位GB。
  is_vdi
    boolean    是否为vdi单会话模式。
  extra_session_type
    string    付费会话类型
    * `GPU` - GPU规格会话
    * `CPU` - 普通CPU规格会话
  extra_session_size
    integer    付费会话个数。
  app_type
    string    服务器组应用类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  create_time
    string    服务器组创建时间。
  update_time
    string    服务器组更新时间。
  storage_mount_policy
    string    用户访问APS的应用时，对应NAS存储目录在APS上的挂载策略。
    * `USER` - 仅挂载个人目录。
    * `SHARE` - 仅挂载共享目录。
    * `ANY` - 挂载目录不做限制(个人和共享NAS存储目录都会自动挂载)。
  enterprise_project_id
    string    企业项目ID(0表示默认企业项目Id)。
  primary_server_group_ids.[N]
    array<string>    主服务器组id列表。
  secondary_server_group_ids.[N]
    array<string>    备服务器组id列表。
  server_group_status
    boolean    服务器是否处于启用状态，true表示处于启用状态 false表示处于禁用状态。
  site_type
    string    站点类型 - CENTER/IES。
  site_id
    string    站点id。
  id
    string    服务器组的唯一标识。
  name
    string    服务器组名称。
  description
    string    服务器组描述。
  image_id
    string    服务器组关联的镜像ID，用于创建对应组下的云服务器。
  os_type
    string    系统类型，当前仅支持Windows。
    * `Linux` -
    * `Windows` -
    * `Other` -
  product_id
    string    产品id。
  subnet_id
    string    网卡对应的子网ID。
  system_disk_type
    string    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
  system_disk_size
    integer    磁盘容量，单位GB。
  is_vdi
    boolean    是否为vdi单会话模式。
  extra_session_type
    string    付费会话类型
    * `GPU` - GPU规格会话
    * `CPU` - 普通CPU规格会话
  extra_session_size
    integer    付费会话个数。
  app_type
    string    服务器组应用类型：
    * `SESSION_DESKTOP_APP` - 会话桌面app
    * `COMMON_APP` - 普通app
  create_time
    string    服务器组创建时间。
  update_time
    string    服务器组更新时间。
  storage_mount_policy
    string    用户访问APS的应用时，对应NAS存储目录在APS上的挂载策略。
    * `USER` - 仅挂载个人目录。
    * `SHARE` - 仅挂载共享目录。
    * `ANY` - 挂载目录不做限制(个人和共享NAS存储目录都会自动挂载)。
  enterprise_project_id
    string    企业项目ID(0表示默认企业项目Id)。
  primary_server_group_ids.[N]
    array<string>    主服务器组id列表。
  secondary_server_group_ids.[N]
    array<string>    备服务器组id列表。
  server_group_status
    boolean    服务器是否处于启用状态，true表示处于启用状态 false表示处于禁用状态。
  site_type
    string    站点类型 - CENTER/IES。
  site_id
    string    站点id。
  app_server_flavor_count
    integer    服务器配置总数量。
  app_server_count
    integer    服务器总数量。
  app_group_count
    integer    关联应用组的总数量。
  image_name
    string    镜像名称。
  product_info.product_id
    string    产品id。
  product_info.flavor_id
    string    规格ID。
  product_info.type
    string    产品类型：
    - BASE：表示产品基础套餐，套餐镜像中不包括除操作系统之外的其他商业软件，私有镜像场景只能使用此类套餐。
    - ADVANCED：表示产品高级套餐，套餐镜像中包括了一些商业软件。
  product_info.architecture
    string    产品架构，当前仅支持x86。
    - x86
    - arm
  product_info.cpu
    string    CPU。
  product_info.cpu_desc
    string    CPU描述。
  product_info.memory
    string    内存大小，单位兆：M。
  product_info.is_gpu
    boolean    是否是GPU类型的规格。
  product_info.system_disk_type
    string    系统盘类型：
    - SSD：超高IO磁盘
    - SAS：高IO磁盘
  product_info.system_disk_size
    string    系统盘大小。
  product_info.gpu_desc
    string    GPU描述。
  product_info.descriptions
    string    产品描述。
  product_info.charge_mode
    string    套餐标识。
    - 1：表示包周期。
    - 0：表示按需。
  product_info.contain_data_disk
    boolean    套餐计费是否包含了数据盘。
  product_info.resource_type
    string    资源类型:
    -hws.resource.type.workspace.volume： 云办公桌面磁盘
    -hws.resource.type.workspace.desktop： 云办公桌面
    -hws.resource.type.workspace.appstream： 云应用
    -hws.resource.type.workspace.appstreamsession： 云应用多会话
  product_info.cloud_service_type
    string    云服务类型：
    - hws.service.type.vdi
    - hws.service.type.marketplace
  product_info.volume_product_type
    string    磁盘产品类型：
    - workspace
  product_info.sessions
    integer    套餐默认支持的最大会话数。
  product_info.status
    string    产品套餐在销售模式下的状态，取值自ECS的cond:operation:status。
    不配置时等同于normal在售状态。
    * `normal` - 正常商用
    * `abandon` - 下线（即不显示）
    * `sellout` - 售罄
    * `obt` - 公测
    * `obt_sellout` - 公测售罄
    * `promotion` - 推荐(等同normal，也是商用)
  product_info.cond_operation_az
    string    产品套餐在可用区的状态，配套status使用。
    > - 此参数是AZ级配置，优选取此参数的值，某个AZ没有在此参数中配置时默认使用status参数的取值。
    > - 配置格式“az(xx)”。()内为某个AZ的flavor状态，()内必须要填有状态，不填为无效配置。
    > - 例如：套餐在某个region的az0正常商用，az1售罄，az2公测，az3正常商用，其他az显示下线，可配置为：
    >   - “status”设置为：“abandon” 。
    >   - “cond_operation_az”设置为：“az0(normal), az1(sellout), az2(obt), az3(normal)”。
    > -  说明：如果flavor在某个AZ下的状态与status配置状态不同，必须配置该参数。
  product_info.sub_product_list.[N]
    array<string>    专属主机的子产品。
  product_info.domain_ids.[N]
    array<string>    产品属于专有的domainId。
  product_info.package_type
    string    套餐类型：
    - general：表示产品通用套餐。
    - dedicated：表示产品专属主机套餐。
  product_info.expire_time
    string    产品套餐过期时间，产品将在该时间点后逐步下架。
  product_info.support_gpu_type
    string    产品套餐支持的GPU类型：
    - A30
    - A40
    - A100
    - RTX5000
  subnet_name
    string    子网名称。
  scaling_policy.enable
    boolean    是否启用策略,默认启用：
    'true': 启用
    'false': 禁用
  scaling_policy.max_scaling_amount
    integer    最大扩容数量。
  scaling_policy.single_expansion_count
    integer    单次扩容数量。
  scaling_policy.scaling_policy_by_session.session_usage_threshold
    integer    分组的总会话使用率(达到该阈值后扩容)。
  scaling_policy.scaling_policy_by_session.shrink_after_session_idle_minutes
    integer    给定时间内无会话连接的的实例进行释放。
  scaling_policy.scaling_policy_by_resource.cpu_usage_threshold
    integer    分组的总cpu使用率(达到阈值后扩容)。
  scaling_policy.scaling_policy_by_resource.mem_usage_threshold
    integer    分组的总mem使用率(达到该阈值后扩容)。
  scaling_policy.scaling_policy_by_resource.gpu_usage_threshold
    integer    分组的总显存使用率(达到该阈值后扩容)。
  tags.[N].key
    string    键。最大长度128个unicode字符。
    1. 可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
    2. 两头不能有空白字符
  tags.[N].value
    string    值。每个值最大长度255个unicode字符。
    1. 可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
  ou_name
    string    默认组织名称。
  flavors.[N].id
    string    服务器对应的规格ID。
  flavors.[N].links.[N].rel
    string    快捷链接标记名称。
  flavors.[N].links.[N].hrel
    string    对应快捷链接。
  project_name
    string    项目名称。
  image_min_disk
    integer    镜像运行的最小内存，单位为MB，默认设置为0。
  route_policy.max_session
    integer    单台服务器最大的连接会话数。
  route_policy.cpu_threshold
    integer    cpu使用率阈值，单位为%。
  route_policy.gpu_threshold
    integer    gpu显存使用率阈值，单位为%。
  route_policy.mem_threshold
    integer    内存使用率阈值，单位为%。
  image_product_id
    string    镜像的产品id。
  image_type
    string    镜像类型：
    - gold：云市场镜像
    - private：私有镜像
  ip_virtual.enable
    boolean    是否启用虚拟IP功能。
    启用虚拟IP功能将占用额外的ip地址，注意合理规划网络ip数量。
    约束：
    * 只支持windows镜像。
    * 只支持在创建服务器组时设置功能开关，不支持更新功能开关。
    * 只支持具备dhcp动态分配ip能力的网络。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_group_count": "1",
  "app_server_count": "1",
  "app_server_flavor_count": "1",
  "app_type": "SESSION_DESKTOP_APP",
  "create_time": "2022-03-07T10:40:43.858Z",
  "description": "XXX公司 软件开发应用服务器组。",
  "enterprise_project_id": "0",
  "extra_session_size": 1,
  "extra_session_type": "CPU",
  "flavors": [
    {
      "id": "asdfjkl-2131f-xxx-123123",
      "links": [
        {
          "hrel": "",
          "rel": ""
        }
      ]
    }
  ],
  "id": "1",
  "image_id": "a6ea73e0-9f4b-11ec-b909-0242ac120002",
  "image_min_disk": "10",
  "image_name": "Huawei cloud EulerOs 1.0 64bit",
  "image_product_id": "string",
  "image_type": "string",
  "ip_virtual": {
    "enable": false
  },
  "is_vdi": false,
  "name": "流程开发应用服务器组",
  "os_type": "windows",
  "ou_name": "wksappusers",
  "primary_server_group_ids": [
    "string"
  ],
  "product_id": "workspace.x86.general.xlarge2",
  "product_info": {
    "architecture": "x86",
    "charge_mode": 1,
    "cloud_service_type": "hws.service.type.xxxxx",
    "cond_operation_az": "cn-north-5a(normal),cn-north-5b(abandon),cn-north-5c(sellout)",
    "contain_data_disk": false,
    "cpu": 2,
    "cpu_desc": "云应用通用型|4核|8GB内存。",
    "descriptions": "GPU图形加速DG4型|32核128G内存32G显存|P02",
    "domain_ids": [
      "xxx",
      "xxxx"
    ],
    "expire_time": "2022-03-07T10:40:43Z",
    "flavor_id": "c3.large.4",
    "gpu_desc": "GPU图形加速",
    "is_gpu": false,
    "memory": 4096,
    "package_type": "general",
    "product_id": "workspace.appstream.general.2xlarge.4",
    "resource_type": "hws.resource.type.xxxx.vm",
    "sessions": 2,
    "status": "string",
    "sub_product_list": [
      "xxx",
      "xxxx"
    ],
    "support_gpu_type": "A40",
    "system_disk_size": 80,
    "system_disk_type": "SAS",
    "type": "BASE",
    "volume_product_type": "workspace"
  },
  "project_name": "default",
  "route_policy": {
    "cpu_threshold": 85,
    "max_session": 2,
    "mem_threshold": 85
  },
  "scaling_policy": {
    "enable": true,
    "max_scaling_amount": 10,
    "scaling_policy_by_resource": {
      "gpu_usage_threshold": 55,
      "mem_usage_threshold": 60
    },
    "scaling_policy_by_session": {
      "session_usage_threshold": 85,
      "shrink_after_session_idle_minutes": 60
    },
    "single_expansion_count": 1
  },
  "secondary_server_group_ids": [
    "string"
  ],
  "server_group_status": false,
  "site_id": "ae985216-83fa-46b6-ab03-a36dcb3dd05a",
  "site_type": "CENTER",
  "storage_mount_policy": "ANY",
  "subnet_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
  "subnet_name": "string",
  "system_disk_size": 10,
  "system_disk_type": "SSD",
  "tags": [
    {
      "key": "demo01",
      "value": "01"
    }
  ],
  "update_time": "2022-03-07T10:40:43.858Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
