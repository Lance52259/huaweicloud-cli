# ListVolumeProductInfo

查询磁盘产品信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/volume/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    可用分区。
  --volume_type
    optional    string    query    磁盘类型（多个磁盘类型用逗号隔开）：
    - SATA: 普通IO磁盘
    - SAS：高IO磁盘
    - SSD：超高IO磁盘
```

## 请求示例

```bash
hcloud Workspace ListVolumeProductInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volumes.[N].resource_spec_code
    string    产品ID。
  volumes.[N].volume_type
    string    磁盘类型：
    - SATA: 普通IO磁盘
    - SAS：高IO磁盘
    - SSD：超高IO磁盘
  volumes.[N].volume_product_type
    string    产品类型：workspace。
  volumes.[N].resource_type
    string    资源类型。
  volumes.[N].cloud_service_type
    string    云服务类型。
  volumes.[N].domain_ids.[N]
    array<string>    该磁盘支持的专有域id（domainId）。
  volumes.[N].name.[N].language
    string    语言。
  volumes.[N].name.[N].value
    string    值。
  volumes.[N].status
    string    产品状态，normal：正常、sellout：售空。
  volumes.[N].iops.resource_spec_code
    string    产品ID。
  volumes.[N].iops.min
    integer    最小值。
  volumes.[N].iops.max
    integer    最大值。
  volumes.[N].iops.range_by_size
    number    可取值范围，<=rangeBySize乘size。
  volumes.[N].throughput.resource_spec_code
    string    产品ID。
  volumes.[N].throughput.min
    integer    最小值。
  volumes.[N].throughput.max
    integer    最大值。
  volumes.[N].throughput.range_by_iops
    number    可取值范围，<=rangeByIops乘iops。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volumes": [
    {
      "cloud_service_type": "hws.service.type.vdi",
      "iops": {
        "max": 128000,
        "min": 3000,
        "range_by_size": 500,
        "resource_spec_code": "workspace.volume.iops"
      },
      "name": [
        {
          "language": "en-us",
          "value": "Ultra high IO Disk"
        },
        {
          "language": "zh-cn",
          "value": "超高IO磁盘"
        }
      ],
      "resource_spec_code": "workspace.volume.ultrahigh",
      "resource_type": "hws.resource.type.workspace.volume",
      "throughput": {
        "max": 1000,
        "min": 125,
        "range_by_iops": 0.25,
        "resource_spec_code": "workspace.volume.throughput"
      },
      "volume_product_type": "workspace",
      "volume_type": "SSD"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
