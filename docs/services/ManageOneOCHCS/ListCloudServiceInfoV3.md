# ListCloudServiceInfoV3

查询云服务相关信息

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v3/cloud-services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --indexName
    required    string    query    云服务索引
  --name
    optional    string    query    云服务名称
  --regionId
    optional    string    query    区域标识，通过查询区域信息接口获取该参数值
  --version
    optional    string    query    云服务版本
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListCloudServiceInfoV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListCloudServiceInfoV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "indexName": "value",
    "name": "value",
    "regionId": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListCloudServiceInfoV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  associatedCloudServiceIds
    array    关联云服务部署信息ID列表
  dataSource
    string    数据来源
  extendInfos
    array    云服务扩展参数
  extendInfos.key
    string    键
  extendInfos.remark
    string    描述
  extendInfos.value
    string    值
  id
    string    ID
  indexName
    string    云服务索引
  isLocal
    boolean    是否本地
  isRollback
    boolean    是否用于回退
  name
    string    云服务名称
  needDeleteExtendInfos
    array    需要删除的云服务扩展参数
  nodeIds
    array    部署节点ID列表
  nodeNames
    array    节点名称列表
  regionCode
    string    区域Code
  regionId
    string    区域ID
  services
    array    云服务包含的服务；创建云服务部署信息时必填。
  services.components
    array    组件。更新或者创建云服务服务信息时必填
  services.components.dataSource
    string    数据来源
  services.components.id
    string    微服务Id, 不需要传递.
  services.components.indexName
    string    微服务索引。
  services.components.name
    string    微服务名称。
  services.components.nodeIds
    array    部署节点ID列表；更新或创建云服务部署信息时，nodeNames或nodeIds不能同时为空，至少填一个
  services.components.nodeNames
    array    微服务部署的节点名称，支持正则匹配；更新或创建云服务部署信息时，nodeNames或nodeIds不能同时为空，至少填一个
  services.components.regionId
    string    区域ID
  services.components.schemaNodeIds
    object    schema 与 关联的部署节点Id
  services.components.schemaNodeIds.{*}
    object    -
  services.components.schemaNodeNames
    object    schema 与 关联的部署节点名称
  services.components.schemaNodeNames.{*}
    object    -
  services.components.version
    string    微服务版本。
  services.dataSource
    string    数据来源
  services.extendInfos
    array    服务扩展参数
  services.extendInfos.key
    string    键
  services.extendInfos.remark
    string    描述
  services.extendInfos.value
    string    值
  services.id
    string    服务Id. 不需要传递
  services.indexName
    string    服务索引名称。
  services.name
    string    服务名称。
  services.regionId
    string    区域ID
  services.version
    string    服务版本。
  systemLanguage
    string    用户系统语言
  timezone
    string    云服务时区
  version
    string    云服务版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "associatedCloudServiceIds": [
      "string"
    ],
    "dataSource": "mannual",
    "extendInfos": [
      {
        "key": "string",
        "remark": "string",
        "value": "string"
      }
    ],
    "id": "string",
    "indexName": "string",
    "isLocal": true,
    "isRollback": true,
    "name": "string",
    "needDeleteExtendInfos": [
      "string"
    ],
    "nodeIds": [
      "string"
    ],
    "nodeNames": [
      "string"
    ],
    "regionCode": "string",
    "regionId": "string",
    "services": [
      {
        "components": [
          {
            "dataSource": "mannual",
            "id": "string",
            "indexName": "string",
            "name": "string",
            "nodeIds": [
              "string"
            ],
            "nodeNames": [
              "string"
            ],
            "regionId": "string",
            "schemaNodeIds": {
              "{*}": {}
            },
            "schemaNodeNames": {
              "{*}": {}
            },
            "version": "string"
          }
        ],
        "dataSource": "mannual",
        "extendInfos": [
          {
            "key": "string",
            "remark": "string",
            "value": "string"
          }
        ],
        "id": "string",
        "indexName": "string",
        "name": "string",
        "regionId": "string",
        "version": "string"
      }
    ],
    "systemLanguage": "zh_CN",
    "timezone": "string",
    "version": "string"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
