# ListFlavors

查询边缘规格列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/cloudservers/flavors`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --area
    optional    string    query    边缘规格所在大区。
    
    大小写通用，皆支持。
    支持多个查询，中间使用“,”分隔。
  --city
    optional    string    query    边缘规格所在城市。
    
    大小写通用，皆支持。
    支持多个查询，中间使用“,”分隔。
  --id
    optional    string    query    查询条件，规格的ID。
  --limit
    optional    integer    query    查询返回边缘实例规格列表当前页面的数量 。
    取值范围：0~1000。
  --name
    optional    string    query    查询条件，规格的名称。
  --offset
    optional    integer    query    页码。
    当前页面数，默认为1。
    取值大于等于0，取值为0时返回第1页。
  --operator
    optional    string    query    边缘规格支持运营商。
    
    大小写通用，皆支持。
    支持多个查询，中间使用“,”分隔。
  --province
    optional    string    query    边缘规格所在省份。
    
    大小写通用，皆支持。
    支持多个查询，中间使用“,”分隔。
  --site_ids
    optional    string    query    查询条件，边缘规格站点列表，站点之间用“,”分隔。
```

## 请求示例

1. 执行 `hcloud IEC ListFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "area": "value",
    "city": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operator": "value",
    "province": "value",
    "site_ids": "value"
  }
}
```

```bash
hcloud IEC ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    边缘实例规格数量。
  flavors.[N].id
    string    边缘实例规格的ID。
  flavors.[N].name
    string    边缘实例规格的名称。
  flavors.[N].disk
    string    边缘实例规格对应要求系统盘大小。
    
    当前未使用该参数，缺省值为0。
  flavors.[N].ram
    integer    边缘实例规格对应的内存大小，单位为MB。
  flavors.[N].vcpus
    string    边缘实例规格对应的CPU核数。
  flavors.[N].os_extra_specs.cond:operation:status
    string    此参数是Region级配置，某个AZ没有在cond:operation:az参数中配置时默认使用此参数的取值。不配置或无此参数时等同于“normal”。
  flavors.[N].os_extra_specs.ecs:generation
    string    边缘实例类型的代数。
  flavors.[N].os_extra_specs.ecs:performancetype
    string    边缘实例规格的分类。
  flavors.[N].os_extra_specs.ecs:virtualization_env_types
    string    虚拟化类型。
  flavors.[N].os_extra_specs.info:cpu:name
    string    此参数是规格的CPU详细信息。
  flavors.[N].os_extra_specs.info:gpu:name
    string    此参数是规格的GPU详细信息。
  flavors.[N].os_extra_specs.pci_passthrough:alias
    string    P1型本地直通GPU的型号和数量，参数值可设置为“nvidia-p100:1”，表示使用该规格创建的边缘实例将占用1张NVIDIA P100显卡。
  flavors.[N].os_extra_specs.pci_passthrough:enable_gpu
    string    显卡是否直通。 值为“true”，表示GPU直通。
  flavors.[N].os_extra_specs.pci_passthrough:gpu_specs
    string    G1型和G2型边缘实例应用的技术，包括GPU虚拟化和GPU直通。
  flavors.[N].os_extra_specs.resource_type
    string    资源类型，resource_type是为了区分边缘实例的物理主机类型。
  flavors.[N].os_extra_specs.cond:network
    string    网络约束
    
    支持网络特性，不配置时以控制台默认配置为准。
  flavors.[N].os_flavor_access_is_public
    boolean    扩展属性，flavor是否给所有租户使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "flavors": [
    {
      "disk": "100",
      "id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848",
      "name": "c3.large",
      "os_extra_specs": {
        "cond:operation:status": "normal",
        "ecs:generation": "c3",
        "ecs:performancetype": "cpuv1",
        "ecs:virtualization_env_types": "FusionCompute",
        "info:cpu:name": "Intel SkyLake 6151 3.0GHz / Intel Cascade Lake 6278 2.6GHz",
        "info:gpu:name": "1 * NVIDIA Quadro RTX5000 / 1 * 16G",
        "pci_passthrough:alias": "nvidia-p100:1",
        "pci_passthrough:enable_gpu": true,
        "pci_passthrough:gpu_specs": "m60_1q:virt:1",
        "resource_type": "IOoptimizedC3_2"
      },
      "os_flavor_access_is_public": "true",
      "ram": 2048,
      "vcpus": "c3.large"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
