# NovaShowFlavor

根据云服务器规格ID，查询云服务器规格详情信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/flavors/{{flavor_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --flavor_id
    required    string    path    规格id。
```

## 请求示例

```bash
hcloud ECS NovaShowFlavor --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavor.id
    string    云服务器规格ID。
  flavor.name
    string    云服务器规格名称。
  flavor.vcpus
    integer    该云服务器规格对应的CPU核数。
  flavor.ram
    integer    该云服务器规格对应的内存大小，单位为MB。
  flavor.disk
    integer    云服务器规格对应要求系统盘大小。
    
    当前未使用该参数，缺省值为0。
  flavor.swap
    string    云服务器规格对应要求的交换分区大小。
    
    当前未使用该参数，缺省值为""。
  flavor.OS-FLV-EXT-DATA:ephemeral
    integer    扩展属性，临时盘大小。
    
    当前未使用该参数，缺省值为0。
  flavor.OS-FLV-DISABLED:disabled
    boolean    扩展属性，该云服务器规格是否禁用。
    
    当前未使用该参数，缺省值为false。
  flavor.rxtx_factor
    number    云服务器可使用网络带宽与网络硬件带宽的比例。
    
    当前未使用该参数，缺省值为1.0。
  flavor.os-flavor-access:is_public
    boolean    扩展属性，flavor是否给所有租户使用。
    
    true：表示给所有租户使用。
    false：表示给指定租户使用。
    缺省值为true。
  flavor.links.[N].href
    string    相应资源的链接。
  flavor.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavor": {
    "OS-FLV-DISABLED:disabled": null,
    "OS-FLV-EXT-DATA:ephemeral": 0,
    "description": null,
    "disk": 80,
    "id": "104",
    "links": [
      {
        "href": "https://compute.Region.dc1.domainname.com/v2/a1d8bff5d3d240adab0665cf6843c770/flavors/104",
        "rel": "self"
      },
      {
        "href": "https://compute.Region.dc1.domainname.com/a1d8bff5d3d240adab0665cf6843c770/flavors/104",
        "rel": "bookmark"
      }
    ],
    "name": "m1.large",
    "os-flavor-access:is_public": null,
    "ram": 8192,
    "rxtx_cap": null,
    "rxtx_factor": null,
    "rxtx_quota": null,
    "swap": "",
    "vcpus": 4
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
