# ListProducts

该接口用于查询云桌面支持的产品套餐列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --architecture
    optional    string    query    架构类型，当前支持：arm、x86。
  --availability_zone
    optional    string    query    可用分区。
  --charge_mode
    optional    string    query    周期套餐标识。0表示包周期，1表示按需。
  --limit
    optional    integer    query    每页数量，范围0-100，默认100。
  --offset
    optional    integer    query    偏移量，默认0。
  --os_type
    optional    string    query    产品套餐的操作系统类型，当前支持：Windows、Linux。
  --package_type
    optional    string    query    套餐系列。
  --product_id
    optional    string    query    产品ID。指定该参数会返回支持变更规格的套餐信息。
```

## 请求示例

1. 执行 `hcloud Workspace ListProducts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListProducts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "architecture": "value",
    "availability_zone": "value",
    "charge_mode": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "package_type": "value",
    "product_id": "value"
  }
}
```

```bash
hcloud Workspace ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  os_type
    string    套餐所支持操作系统类型。请求参数有os_type时，才有此参数。
  architecture
    string    产品架构。请求参数有package_type=agile时，才有此参数。
  availability_zone
    string    可用分区。请求参数有availability_zone时，才有此参数。
  products.[N].product_id
    string    产品id。
  products.[N].type
    string    产品类型。取值为：
    BASE：表示产品基础套餐，套餐镜像中不包括除操作系统之外的其他商业软件，私有镜像场景只能使用此类套餐。
  products.[N].architecture
    string    产品架构，当前支持：arm、x86。
  products.[N].cpu
    string    cpu。
  products.[N].cpu_desc
    string    cpu描述。
  products.[N].memory
    string    内存。
  products.[N].is_gpu
    boolean    是否是GPU类型的规格。
  products.[N].vram
    string    显存大小，单位GB。
  products.[N].system_disk_type
    string    系统盘类型。
  products.[N].system_disk_size
    string    系统盘大小，单位GB。
  products.[N].data_disk_size
    string    数据盘大小，单位GB。
  products.[N].gpu_desc
    string    GPU描述。
  products.[N].bill_switch
    string    话单开关，默认on,on-出话单模式,off-关话单模式,只支持反序列化，不支持序列化，不在接口中展示。
  products.[N].descriptions
    string    产品描述。
  products.[N].product_desc.{*}
    string    产品名称<语言，各语言对应的产品描述>。
  products.[N].charge_mode
    string    周期套餐标识。0表示包周期，1表示按需。
  products.[N].contain_data_disk
    boolean    套餐计费是否包含了数据盘,off-不包含。
  products.[N].resource_type
    string    资源规格。
  products.[N].cloud_service_type
    string    云服务编码。
  products.[N].volume_product_type
    string    磁盘产品类型。
  products.[N].domain_ids.[N]
    array<string>    该产品套餐支持的专有域id（domainId）。
  products.[N].status
    string    产品状态，normal：正常、sellout：售空、abandon：下线。
  products.[N].package_type
    string    套餐类型。
    - ultimate：尊享版
    - enterprise：企业版
    - general: 通用办公版
    - workstation: 云工作站
    - dedicated: 专属办公版
    - solver: 解算版
    - agile: 敏捷办公版
  products.[N].name.{*}
    string    产品名称<语言，各语言对应的产品名>。
  products.[N].share_space_size
    integer    协同方数。该套餐支持的最大协同人数。
  total_count
    integer    对象总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "products": [
    {
      "architecture": "x86",
      "bill_switch": "on",
      "charge_mode": "0",
      "cloud_service_type": "hws.service.type.vdi",
      "contain_data_disk": false,
      "cpu": "2",
      "descriptions": "尊享办公|2核|4GB内存",
      "domain_ids": [],
      "is_gpu": false,
      "memory": "4096",
      "name": {
        "en_us": "Ultimate Desktop",
        "zh_cn": "尊享办公型"
      },
      "package_type": "ultimate",
      "product_id": "workspace.x86.ultimate.large2",
      "resource_type": "hws.resource.type.workspace.desktop",
      "status": "normal",
      "system_disk_size": "140",
      "system_disk_type": "SAS",
      "type": "BASE",
      "volume_product_type": "workspace"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
