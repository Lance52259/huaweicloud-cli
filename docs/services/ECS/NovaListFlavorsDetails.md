# NovaListFlavorsDetails

查询云服务器规格信息列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/flavors/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --limit
    optional    integer    query    查询返回server group数量限制。
  --marker
    optional    string    query    以单页最后一条flavor的ID作为分页标记。
  --minDisk
    optional    integer    query    最小的硬盘规格，单位GB，大于等于此规格的都可以查询到。
  --minRam
    optional    integer    query    最小的内存规格，单位MB，大于等于此规格的都可以查询到。
  --sort_dir
    optional    string    query    升序/降序排序，默认值为：asc。可以指定的参数为asc/desc。
  --sort_key
    optional    string    query    排序字段，默认值为：flavorid。可以指定的其他key为name/ memory_mb/vcpus/root_gb/flavorid。
```

## 请求示例

1. 执行 `hcloud ECS NovaListFlavorsDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaListFlavorsDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "minDisk": 1,
    "minRam": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud ECS NovaListFlavorsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavors.[N].id
    string    云服务器规格ID。
  flavors.[N].name
    string    云服务器规格名称。
  flavors.[N].vcpus
    integer    该云服务器规格对应的CPU核数。
  flavors.[N].ram
    integer    该云服务器规格对应的内存大小，单位为MB。
  flavors.[N].disk
    integer    云服务器规格对应要求系统盘大小。
    
    当前未使用该参数，缺省值为0。
  flavors.[N].swap
    string    云服务器规格对应要求的交换分区大小。
    
    当前未使用该参数，缺省值为""。
  flavors.[N].OS-FLV-EXT-DATA:ephemeral
    integer    扩展属性，临时盘大小。
    
    当前未使用该参数，缺省值为0。
  flavors.[N].OS-FLV-DISABLED:disabled
    boolean    扩展属性，该云服务器规格是否禁用。
    
    当前未使用该参数，缺省值为false。
  flavors.[N].rxtx_factor
    number    云服务器可使用网络带宽与网络硬件带宽的比例。
    
    当前未使用该参数，缺省值为1.0。
  flavors.[N].os-flavor-access:is_public
    boolean    扩展属性，flavor是否给所有租户使用。
    
    true：表示给所有租户使用。
    false：表示给指定租户使用。
    缺省值为true。
  flavors.[N].links.[N].href
    string    相应资源的链接。
  flavors.[N].links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  flavors_links.[N].href
    string    相应资源的链接。
  flavors_links.[N].rel
    string    对应快捷链接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": 0,
      "disk": 0,
      "id": "c3.2xlarge.2",
      "links": [
        {
          "href": "https://compute.region.xxx.com/v2.1/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.2",
          "rel": "self"
        },
        {
          "href": "https://compute.region.xxx.com/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.2",
          "rel": "bookmark"
        }
      ],
      "name": "c3.2xlarge.2",
      "os-flavor-access:is_public": true,
      "ram": 16384,
      "rxtx_factor": 1,
      "swap": "",
      "vcpus": 8
    },
    {
      "OS-FLV-DISABLED:disabled": false,
      "OS-FLV-EXT-DATA:ephemeral": 0,
      "disk": 0,
      "id": "c3.2xlarge.4",
      "links": [
        {
          "href": "https://compute.region.xxx.com/v2.1/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.4",
          "rel": "self"
        },
        {
          "href": "https://compute.region.xxx.com/743b4c0428d94531b9f2add666642e6b/flavors/c3.2xlarge.4",
          "rel": "bookmark"
        }
      ],
      "name": "c3.2xlarge.4",
      "os-flavor-access:is_public": true,
      "ram": 32768,
      "rxtx_factor": 1,
      "swap": "",
      "vcpus": 8
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
