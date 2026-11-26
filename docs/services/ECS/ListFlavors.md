# ListFlavors

查询云服务器规格详情信息和规格扩展信息列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/flavors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    可用区，需要指定可用区（AZ）的名称或者ID或者code。
    
    可通过接口 [查询可用区列表接口](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=ECS&api=NovaListAvailabilityZones) 获取，也可参考[地区和终端节点](https://developer.huaweicloud.com/endpoint)获取。
  --flavor_id
    optional    string    query    规格id
  --limit
    optional    integer    query    查询返回云服务器规格列表当前页面的数量。默认为1000
  --marker
    optional    string    query    从marker指定的flavor_id的下一条数据开始查询
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS ListFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListFlavors --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "flavor_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].id
    string    云服务器规格的ID。
  flavors.[N].name
    string    云服务器规格的名称。
  flavors.[N].vcpus
    string    云服务器规格对应的CPU核数。
  flavors.[N].ram
    integer    云服务器规格对应的内存大小，单位为MB。
  flavors.[N].disk
    string    云服务器规格对应要求的系统盘大小。
    
    当前未使用该参数，缺省值为0。
  flavors.[N].swap
    string    云服务器规格对应要求的交换分区大小。
    
    当前未使用该参数，缺省值为""。
  flavors.[N].OS-FLV-EXT-DATA:ephemeral
    integer    扩展属性，临时盘大小。
    
    当前未使用该参数，缺省值为0
  flavors.[N].OS-FLV-DISABLED:disabled
    boolean    扩展属性，该云服务器规格是否禁用。
    
    当前未使用该参数，缺省值为false。
  flavors.[N].rxtx_factor
    number    云服务器可使用网络带宽与网络硬件带宽的比例。
    
    当前未使用该参数，缺省值为1.0。
  flavors.[N].rxtx_quota
    string    云服务器可使用网络带宽的软限制。
    
    当前未使用该参数，缺省值为null。
  flavors.[N].rxtx_cap
    string    云服务器可使用网络带宽的硬限制。
    
    当前未使用该参数，缺省值为null。
  flavors.[N].os-flavor-access:is_public
    boolean    扩展属性，flavor是否给所有租户使用。
    
    - true：表示给所有租户使用。
    - false：表示给指定租户使用。
    
    缺省值为true。
  flavors.[N].links.[N].href
    string    对应快捷链接。
  flavors.[N].links.[N].rel
    string    快捷链接标记名称。
  flavors.[N].links.[N].type
    string    快捷链接类型，当前接口未使用，缺省值为null。
  flavors.[N].os_extra_specs.ecs:performancetype
    string    云服务器规格的分类：
    
    - normal：通用型
    - entry：通用入门型
    - cpuv1：计算I型
    - cpuv2：计算II型
    - computingv3：通用计算增强型
    - kunpeng_computing：鲲鹏通用计算增强型
    - kunpeng_highmem：鲲鹏内存优化型
    - highmem：内存优化型
    - saphana：大内存型
    - diskintensive：磁盘增强型
    - highio：超高I/O型
    - ultracpu：超高性能计算型
    - gpu：GPU加速型
    - fpga：FPGA加速型
    - ascend：AI加速型
    
    > 说明：
    
    - 早期注册的规格该字段为hws:performancetype。
  flavors.[N].os_extra_specs.hw:numa_nodes
    string    主机的物理cpu数量。
  flavors.[N].os_extra_specs.resource_type
    string    资源类型。resource_type是为了区分云服务器的物理主机类型。
  flavors.[N].os_extra_specs.hpet_support
    string    弹性运服务器高精度时钟是否开启，开启为true，否则为false。（该字段是否返回根据云服务器规格而定）
  flavors.[N].os_extra_specs.instance_vnic:type
    string    网卡类型，值固定为“enhanced”，表示使用增强型网络的资源创建云服务器。
  flavors.[N].os_extra_specs.instance_vnic:instance_bandwidth
    string    最大带宽，单位Mbps，最大值为10000。
  flavors.[N].os_extra_specs.instance_vnic:max_count
    string    最大网卡个数，最大为4。
  flavors.[N].os_extra_specs.quota:local_disk
    string    值格式为{type}:{count}:{size}:{safeFormat}，其中：
    
    - type指磁盘类型，当前只支持hdd。
    - count指本地磁盘数量，目前支持d1类型：3/6/12/24，d2类型：2/4/8/12/16/24，d3类型：2/4/8/12/16/24/28。
    - size指单个磁盘容量，单位GB，目前只支持1675（实际磁盘大小为1800，格式化后可用大小为1675）。
    - safeFormat指云服务器本地磁盘是否安全格式化，目前仅支持d1类型：FALSE，d2/d3类型：True。
    
    > 说明：
    
    - 磁盘增强型特有字段。
  flavors.[N].os_extra_specs.quota:nvme_ssd
    string    值格式为{type}:{spec}:{size}:{safeFormat}，其中：
    
    - type指主机上配备的nvme ssd的单卡容量大小，当前只支持1.6T/3.2T。
    - spec指nvme ssd的规格，包括large/small。large表示大规格，small表示小规格。目前仅支持i3类型：large。
    - size指guest使用的盘的容量大小，单位为GB。在spec值为large的情况下，此项即为host单卡大小。在spec值为small的情况下，此为1/4规格或者1/2规格。
    - safeFormat指云服务器本地磁盘是否安全格式化，目前仅支持i3类型：True。
    
    > 说明：
    
    - 超高I/O型特有字段。
  flavors.[N].os_extra_specs.extra_spec:io:persistent_grant
    string    是否支持持久化，值为true。
    
    代表云服务器访问存储的方式为持久化授权。 
    
    > 说明：
    
    - 密集存储D1型特有字段。
  flavors.[N].os_extra_specs.ecs:generation
    string    弹性云服务器类型的代数。
    
    - s1：通用型I代
    - s2：通用型II代
    - s3：通用型
    - m1：内存优化型I代
    - m2：内存优化型II代
    - m3：内存优化型
    - h1：高性能计算型I代
    - h2：高性能计算型II代
    - h3：高性能计算型
    - hi3：超高性能计算型
    - d1：密集存储型I代
    - d2：密集存储型II代
    - d3：磁盘增强型
    - g1：GPU加速型I代
    - g2：GPU加速型II代
    - f1：FPGA高性能型
    - f2：FPGA通用型
    - c3：通用计算增强型
    - e3：大内存型
    - i3：超高I/O型
  flavors.[N].os_extra_specs.ecs:virtualization_env_types
    string    虚拟化类型。
    
    - 如果值为“FusionCompute”，表示弹性云服务器使用基于XEN的虚拟化技术。
    - 如果值为“CloudCompute”，表示弹性云服务器使用基于KVM的虚拟化技术。
  flavors.[N].os_extra_specs.pci_passthrough:enable_gpu
    string    显卡是否直通。
    
    值为“true”，表示GPU直通。
  flavors.[N].os_extra_specs.pci_passthrough:gpu_specs
    string    G1型和G2型云服务器应用的技术，包括GPU虚拟化和GPU直通。
    
    - 如果该规格的云服务器使用GPU虚拟化技术，且GPU卡的型号为M60-1Q，参数值可设置为“m60_1q:virt:1”。
    - 如果该规格的云服务器使用GPU直通技术，且GPU卡的型号为M60，参数值可设置为“m60:direct_graphics:1”。
  flavors.[N].os_extra_specs.pci_passthrough:alias
    string    P1型v本地直通GPU的型号和数量，参数值可设置为“nvidia-p100:1”，表示使用该规格创建的弹性云服务器将占用1张NVIDIA P100显卡。
  flavors.[N].os_extra_specs.cond:operation:status
    string    此参数是Region级配置，某个AZ没有在cond:operation:az参数中配置时默认使用此参数的取值。不配置或无此参数时等同于“normal”。取值范围：
    
    - normal：正常商用
    - abandon：下线（即不显示）
    - sellout：售罄
    - obt：公测
    - promotion：推荐(等同normal，也是商用)
  flavors.[N].os_extra_specs.cond:operation:az
    string    此参数是AZ级配置，某个AZ没有在此参数中配置时默认使用cond:operation:status参数的取值。此参数的配置格式“az(xx)”。()内为某个AZ的flavor状态，()内必须要填有状态，不填为无效配置。状态的取值范围与cond:operation:status参数相同。
    
    例如：flavor在某个region的az0正常商用，az1售罄，az2公测，az3正常商用，其他az显示下线，可配置为：
    
    - “cond:operation:status”设置为“abandon”
    - “cond:operation:az”设置为“az0(normal), az1(sellout), az2(obt), az3(normal)”
    
    > 说明：
    
    - 如果flavor在某个AZ下的状态与cond:operation:status配置状态不同，必须配置该参数。
  flavors.[N].os_extra_specs.quota:max_rate
    string    最大带宽
    
    - 单位Mbps，显示为Gbps时除以1000
  flavors.[N].os_extra_specs.quota:min_rate
    string    基准带宽
    
    - 单位Mbps，显示为Gbps时除以1000
  flavors.[N].os_extra_specs.quota:max_pps
    string    内网最大收发包能力
    
    - 单位个，显示为xx万时除以10000
  flavors.[N].os_extra_specs.cond:operation:charge
    string    计费类型
    
    - 计费场景，不配置时都支持
    - period，包周期
    - demand，按需
  flavors.[N].os_extra_specs.cond:operation:charge:stop
    string    关机是否收费
    
    - 关机是否计费，默认免费：
    - charge
    - free
  flavors.[N].os_extra_specs.cond:spot:operation:az
    string    计费类型
    
    - 计费场景，不配置时都支持
    - period，包周期
    - demand，按需
  flavors.[N].os_extra_specs.cond:operation:roles
    string    允许的角色
    匹配的用户标签（roles的op_gatexxx标签）。不设置时所有用户可见
  flavors.[N].os_extra_specs.cond:spot:operation:status
    string    Flavor在竞价销售模式下的状态
    
    - 不配置时等同abandon
    - normal，正常商用
    - abandon，下线
    - sellout，售罄
    - obt，公测，未申请时提示申请（暂不支持）
    - private，私有，只给特定用户显示（暂不支持）
    - test，试用/免费（暂不支持）
    - promotion，推荐
  flavors.[N].os_extra_specs.cond:network
    string    网络约束
    支持网络特性，不配置时以UI配置为准。
  flavors.[N].os_extra_specs.cond:storage
    string    存储约束
    
    - 支持磁盘特性，不配置时以UI配置为准。
    - scsi，支持scsi
    - localdisk，支持本地盘
    - ib，支持ib
  flavors.[N].os_extra_specs.cond:storage:type
    string    存储约束
    
    - 支持磁盘特性，不配置时以UI配置为准。
  flavors.[N].os_extra_specs.cond:compute:live_resizable
    string    计算约束
    
    - true，支持在线扩容。
    - false或不存在该字段，不支持在线扩容。
  flavors.[N].os_extra_specs.cond:compute
    string    计算约束
    
    - autorecovery，自动恢复特性。
    - 不存在该字段，不支持自动恢复。
  flavors.[N].os_extra_specs.info:gpu:name
    string    -
  flavors.[N].os_extra_specs.info:cpu:name
    string    -
  flavors.[N].os_extra_specs.quota:gpu
    string    -
  flavors.[N].os_extra_specs.quota:vif_max_num
    string    最多支持的弹性网卡个数
  flavors.[N].os_extra_specs.quota:sub_network_interface_max_num
    string    最多支持的辅助弹性网卡个数
  flavors.[N].os_extra_specs.ecs:instance_architecture
    string    该规格对应的CPU架构，且仅鲲鹏实例架构规格返回该字段
    
    - 取值为arm64表示CPU架构为鲲鹏计算。
  flavors.[N].os_extra_specs.network_interface:traffic_mirroring_supported
    string    该规格是否支持流量镜像。
  flavors.[N].os_extra_specs.security:enclave_supported
    string    该规格是否支持QingTian Enclave。
  flavors.[N].os_extra_specs.info:gpus
    string    该规格的GPU卡信息。
    
    name：GPU名称
    memory_mb：GPU显存大小
    count：GPU显卡数量
    alias_prefix：GPU显卡内部别名
  flavors.[N].os_extra_specs.info:asic_accelerators
    string    该规格的加速器信息。
    
    name：加速器名称
    memory_mb：加速器显存大小
    count：加速器显卡数量
    alias_prefix：加速器显卡内部别名
  flavors.[N].os_extra_specs.info:features
    string    规格特性
  flavors.[N].os_extra_specs.hw:cpu_policy
    string    规格的CPU资源绑定策略。（该字段是否返回根据云服务器规格而定）
    
    - dedicated，CPU资源独占绑定。
  flavors.[N].os_extra_specs.hw:cpu_threads
    string    规格的CPU超线程数（每核线程数）。（该字段是否返回根据云服务器规格而定）
    
    - 1，每核1线程，未开启超线程。
    - 2，每核2线程，开启超线程。
  flavors.[N].attachableQuantity.free_scsi
    integer    可挂载scsi卷数。
  flavors.[N].attachableQuantity.free_blk
    integer    可挂载vbd卷数。
  flavors.[N].attachableQuantity.free_disk
    integer    可挂载卷数。
  flavors.[N].attachableQuantity.free_nic
    integer    可挂载网卡数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": 0,
      "attachableQuantity": {
        "free_blk": 12,
        "free_disk": 20,
        "free_nic": 4,
        "free_scsi": 20
      },
      "disk": "0",
      "id": "ai1.2xlarge.4",
      "links": [
        {
          "href": "https://compute-ext.region.eu-de.otc-tsi.de/v1.0/86a5a7d7a14c4cd19fec1acaa6666173/flavors/ai1.2xlarge.4",
          "rel": "self",
          "type": null
        },
        {
          "href": "https://compute-ext.region.eu-de.otc-tsi.de/86a5a7d7a14c4cd19fec1acaa6666173/flavors/ai1.2xlarge.4",
          "rel": "bookmark",
          "type": null
        }
      ],
      "name": "ai1.2xlarge.4",
      "os-flavor-access:is_public": true,
      "os_extra_specs": {
        "cond:image": "__support_kvm_ascend_310=true",
        "ecs:performancetype": "ascend",
        "ecs:virtualization_env_types": "CloudCompute",
        "hw:cpu_cores": "4",
        "hw:cpu_policy": "dedicated",
        "hw:cpu_sockets": "1",
        "hw:cpu_thread_policy": "require",
        "hw:cpu_threads": "2",
        "hw:mem_page_size": "1048576",
        "hw:numa_nodes": "1",
        "info:ascend:name": "4 * HUAWEI Ascend 310/4* 8G",
        "pci_passthrough:alias": "huawei-atlas600:4",
        "quota:conn_limit_total": "1000000",
        "quota:gpu": "huawei-atlas600",
        "quota:max_pps": "500000",
        "quota:max_rate": "10000",
        "quota:min_rate": "4000",
        "quota:physics_max_rate": "33000",
        "quota:vif_max_num": "4",
        "quota:vif_multiqueue_num": "4",
        "resource_type": "AI1-ASCEND-310"
      },
      "ram": 32768,
      "rxtx_cap": null,
      "rxtx_factor": 1,
      "rxtx_quota": null,
      "swap": "",
      "vcpus": "8"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
