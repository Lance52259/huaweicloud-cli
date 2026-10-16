# ListServiceResources

伙伴在伙伴销售平台根据云服务类型查询关联的资源类型编码和名称，用于查询按需产品的价格或包年/包月产品的价格。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/products/service-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言。中文：zh_CN英文：en_US缺省为zh_CN。
  --service_type_code
    required    string    query    云服务类型编码，例如OBS的云服务类型编码为“hws.service.type.obs”。您可以调用[查询云服务类型列表](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001256679455.html)接口获取。
  --limit
    optional    integer    query    每次查询的数量，默认值为10。此参数不支持携带值为空。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. 执行 `hcloud BSS ListServiceResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListServiceResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "service_type_code": "value"
  }
}
```

```bash
hcloud BSS ListServiceResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  infos.[N].basic_info.resource_type_code
    string    资源类型编码。例如：hws.resource.type.general。
  infos.[N].basic_info.product_owner_service
    string    资源类型归属的服务类型编码。例如：hws.service.type.offline。
  infos.[N].basic_info.name
    string    资源类型名称。例如：通用规格。
  infos.[N].basic_info.description
    string    资源类型描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "infos": [
    {
      "basic_info": {
        "description": "通用规格",
        "name": "通用规格",
        "product_owner_service": "hws.service.type.offline",
        "resource_type_code": "hws.resource.type.general"
      }
    },
    {
      "basic_info": {
        "description": "固定带宽",
        "name": "固定带宽",
        "product_owner_service": "hws.service.type.vpc",
        "resource_type_code": "hws.resource.type.bandwidth"
      }
    },
    {
      "basic_info": {
        "description": "弹性公网IP",
        "name": "弹性公网IP",
        "product_owner_service": "hws.service.type.vpc",
        "resource_type_code": "hws.resource.type.ip"
      }
    },
    {
      "basic_info": {
        "description": "云主机镜像",
        "name": "云主机镜像",
        "product_owner_service": "hws.service.type.ec2",
        "resource_type_code": "hws.resource.type.vm.image"
      }
    },
    {
      "basic_info": {
        "description": "云主机",
        "name": "云主机",
        "product_owner_service": "hws.service.type.ec2",
        "resource_type_code": "hws.resource.type.vm"
      }
    }
  ],
  "total_count": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
