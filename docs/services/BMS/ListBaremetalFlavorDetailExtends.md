# ListBaremetalFlavorDetailExtends

查询裸金属服务器的规格详情和规格的扩展信息。您可以调用此接口查询“baremetal:extBootType”参数取值，以确认某个规格是否支持快速发放

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    可用区，需要指定可用区（AZ）的名称。请参考地区和终端节点获取。
```

## 请求示例

```bash
hcloud BMS ListBaremetalFlavorDetailExtends --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].id
    string    裸金属服务器规格的ID
  flavors.[N].name
    string    裸金属服务器规格的名称
  flavors.[N].vcpus
    string    该裸金属服务器规格对应的CPU核数。
  flavors.[N].ram
    integer    该裸金属服务器规格对应的内存大小，单位为MB。
  flavors.[N].disk
    string    该裸金属服务器规格对应要求系统盘大小，0为不限制。
  flavors.[N].swap
    string    未使用
  flavors.[N].OS-FLV-EXT-DATA:ephemeral
    integer    未使用
  flavors.[N].OS-FLV-DISABLED:disabled
    boolean    未使用
  flavors.[N].rxtx_factor
    number    未使用
  flavors.[N].rxtx_quota
    string    未使用
  flavors.[N].rxtx_cap
    string    未使用
  flavors.[N].os-flavor-access:is_public
    boolean    是否是公共规格。false：私有规格；true：公共规格
  flavors.[N].links.[N].rel
    string    快捷链接标记名称。取值为：self：包含版本号的资源链接，需要立即跟踪时使用此类链接。bookmark：提供了适合长期存储的资源链接。
  flavors.[N].links.[N].href
    string    对应快捷链接
  flavors.[N].links.[N].type
    string    快捷链接类型
  flavors.[N].os_extra_specs.resource_type
    string    识该规格对应的资源类型，取值范围为“ironic”。
  flavors.[N].os_extra_specs.capabilities:cpu_arch
    string    裸金属服务器的CPU架构类型，取值为：x86_64（适用于x86机型）aarch64（适用于ARM机型）
  flavors.[N].os_extra_specs.baremetal:disk_detail
    string    磁盘物理规格描述信息。
  flavors.[N].os_extra_specs.capabilities:hypervisor_type
    string    标示ironic类型的规格。
  flavors.[N].os_extra_specs.baremetal:__support_evs
    string    标识当前的规格是否支持挂载EVS卷。truefalse
  flavors.[N].os_extra_specs.baremetal:extBootType
    string    裸金属服务器启动源。LocalDisk：本地盘Volume：云硬盘（快速发放）
  flavors.[N].os_extra_specs.capabilities:board_type
    string    裸金属服务器的规格类型。格式为规格的缩写，例如规格名称为“physical.o2.medium”，则规格类型为“o2m”。
  flavors.[N].os_extra_specs.baremetal:net_num
    string    实际可挂载网络数量。
  flavors.[N].os_extra_specs.baremetal:netcard_detail
    string    网卡物理规格描述信息。
  flavors.[N].os_extra_specs.baremetal:cpu_detail
    string    CPU物理规格描述信息。
  flavors.[N].os_extra_specs.baremetal:memory_detail
    string    内存物理规格描述信息
  flavors.[N].os_extra_specs.cond:operation:status
    string    裸金属服务器规格状态。不配置时等同于normal。normal：正常商用abandon：下线（即不显示）sellout：售罄obt：公测promotion：推荐（等同normal，也是商用）
  flavors.[N].os_extra_specs.cond:operation:az
    string    在某个AZ的裸金属服务器规格状态。此参数是AZ级配置，某个AZ没有在此参数中配置时默认使用cond:operation:status参数的取值。格式：az(xx)。()内为某个AZ下的裸金属服务器规格状态，()内必须填写状态，不填为无效配置。例如：规格在某个区域的az0正常商用，az1售罄，az2公测，az3正常商用，其他az显示下线，可配置为：“cond:operation:status”设置为“abandon”“cond:operation:az”设置为“az0(normal), az1(sellout), az2(obt), az3(promotion)” 说明：如果规格在某个AZ下的状态与cond:operation:status配置状态不同，必须配置该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": 0,
      "disk": "6707",
      "id": "physical.kl1.3xlarge",
      "links": [
        {
          "href": "https://compute.Region.dc1.domainname.com/v2/bbf1946d374b44a0a2a95533562ba954/flavors/physical.kl1.3xlarge",
          "rel": "self",
          "type": null
        },
        {
          "href": "https://compute.Region.dc1.domainname.com/bbf1946d374b44a0a2a95533562ba954/flavors/physical.kl1.3xlarge",
          "rel": "bookmark",
          "type": null
        }
      ],
      "name": "physical.kl1.3xlarge",
      "os-flavor-access:is_public": false,
      "os_extra_specs": {
        "baremetal:__support_evs": "true",
        "baremetal:cpu_detail": "Intel Xeon E5-2667 V4 (2*8core* 3.2 GHz)",
        "baremetal:disk_detail": "SAS SSD:2*800G Raid 1 + NVMe SSD Card1.6T",
        "baremetal:extBootType": "LocalDisk",
        "baremetal:memory_detail": "256GB DDR4 RAM(GB)",
        "baremetal:net_num": "2",
        "baremetal:netcard_detail": "2 x 2*10GE",
        "capabilities:board_type": "o2m",
        "capabilities:cpu_arch": "x86_64",
        "capabilities:hypervisor_type": "ironic",
        "resource_type": "ironic"
      },
      "ram": 321729,
      "rxtx_cap": null,
      "rxtx_factor": 1,
      "rxtx_quota": null,
      "swap": "",
      "vcpus": "24"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
