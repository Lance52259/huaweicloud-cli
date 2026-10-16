# ListProduct

查询云应用套餐，按照条件过滤。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/product`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --architecture
    optional    string    query    架构类型，当前支持：x86。
    - x86
    - arm
  --availability_zone
    optional    string    query    可用分区，如果不为空，将按可用分区进行过滤后返回。
    - [获取方式详见可用区管理ListAvailabilityZone："GET  /v1/{project_id}/availability-zone"。](tag:HW)[获取方式详见可用区管理ListAvailabilityZone："GET  /v1/{project_id}/availability-zone/summary"。](tag:HCS)
  --charge_mode
    optional    string    query    套餐标识。
    - 1：表示包周期。
    - 0：表示按需。
  --flavor_id
    optional    string    query    如果不为空，将按规格ID进行过滤后返回。
  --os_type
    optional    string    query    产品套餐的操作系统类型，当前支持：Windows。
    - Linux
    - Windows
    - Other
  --package_type
    optional    string    query    套餐类型：
    - general：表示产品通用套餐。
    - dedicated：表示产品专属主机套餐。
  --product_id
    optional    string    query    如果不为空，将按产品ID进行过滤后返回。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp ListProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListProduct --skeleton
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
    "flavor_id": "value",
    "os_type": "value",
    "package_type": "value",
    "product_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zone
    string    可用分区。将服务创建到指定的可用分区。如果不指定则使用系统随机的可用分区。
  os_type
    string    系统类型，当前仅支持Windows。
    * `Linux` -
    * `Windows` -
    * `Other` -
  products.[N].product_id
    string    产品id。
  products.[N].flavor_id
    string    规格ID。
  products.[N].type
    string    产品类型。
    - BASE：表示产品基础套餐，套餐镜像中不包括除操作系统之外的其他商业软件，私有镜像场景只能使用此类套餐。
    - ADVANCED：表示产品高级套餐，套餐镜像中包括了一些商业软件。
  products.[N].architecture
    string    产品架构，当前仅支持x86。
    - x86
    - arm
  products.[N].cpu
    string    CPU。
  products.[N].cpu_desc
    string    CPU描述。
  products.[N].memory
    string    内存大小，单位兆：MB。
  products.[N].is_gpu
    boolean    是否是GPU类型的规格。
  products.[N].system_disk_type
    string    系统盘类型。
  products.[N].system_disk_size
    string    系统盘大小。
  products.[N].gpu_desc
    string    GPU描述。
  products.[N].descriptions
    string    产品描述。
  products.[N].charge_mode
    string    套餐标识。
    - 1：表示包周期。
    - 0：表示按需。
  products.[N].contain_data_disk
    boolean    套餐计费是否包含了数据盘。
  products.[N].resource_type
    string    资源类型。
  products.[N].cloud_service_type
    string    云服务类型。
  products.[N].volume_product_type
    string    磁盘产品类型：
    - workspace
  products.[N].sessions
    integer    套餐默认支持的最大会话数。
  products.[N].status
    string    产品套餐在销售模式下的状态，取值自ECS的cond:operation:status。
    不配置时等同于normal在售状态。
    * `normal` - 正常商用
    * `abandon` - 下线（即不显示）
    * `sellout` - 售罄
    * `obt` - 公测
    * `obt_sellout` - 公测售罄
    * `promotion` - 推荐(等同normal，也是商用)
  products.[N].cond_operation_az
    string    产品套餐在可用区的状态，配套status使用。
    > - 此参数是AZ级配置，优选取此参数的值，某个AZ没有在此参数中配置时默认使用status参数的取值。
    > - 配置格式“az(xx)”。()内为某个AZ的flavor状态，()内必须要填有状态，不填为无效配置。
    > - 例如：套餐在某个region的az0正常商用，az1售罄，az2公测，az3正常商用，其他az显示下线，可配置为：
    >   - “status”设置为：“abandon” 。
    >   - “cond_operation_az”设置为：“az0(normal), az1(sellout), az2(obt), az3(normal)”。 
    > -  说明：如果flavor在某个AZ下的状态与status配置状态不同，必须配置该参数。
  products.[N].sub_product_list.[N]
    array<string>    专属主机的子产品。
  products.[N].domain_ids.[N]
    array<string>    产品属于专有的domainId。
  products.[N].package_type
    string    套餐类型：
    - general：表示产品通用套餐。
    - dedicated：表示产品专属主机套餐。
  products.[N].series_type
    string    系列类型：
    - d7
    - c7
  products.[N].expire_time
    string    产品套餐过期时间,产品将在该时间点后逐步下架。
  products.[N].support_gpu_type
    string    产品套餐支持的GPU类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "products": [
    {
      "architecture": "x86",
      "charge_mode": "0",
      "cloud_service_type": "hws.service.type.vdi",
      "cond_operation_az": "cn-north-7c(abandon),cn-north-7b(abandon),cn-north-7a(sellout)",
      "cpu": "4",
      "descriptions": "s2.xlarge.2 云应用通用型|4核|8GB内存",
      "domain_ids": [],
      "flavor_id": "s2.xlarge.2",
      "is_gpu": false,
      "memory": "8192",
      "package_type": "general",
      "product_id": "workspace.appstream.general.2xlarge.2",
      "resource_type": "hws.resource.type.workspace.appstream",
      "sessions": 10,
      "status": "abandon",
      "type": "BASE",
      "volume_product_type": "workspace"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
