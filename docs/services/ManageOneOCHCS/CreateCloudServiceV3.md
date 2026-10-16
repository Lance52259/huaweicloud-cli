# CreateCloudServiceV3

创建云服务部署信息V3版本，支持指定需要创建的服务和微服务，支持服务添加扩展参数, 支持对服务和微服务添加regionId

**接口SLA：**
注意：当创建的云服务部署信息实例总数超过100左右时，频繁调用查询云服务部署信息接口将会查询失败。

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
- 请求方式：`POST /rest/cmdb/v3/cloud-services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --indexName
    required    string    body    云服务索引
  --version
    required    string    body    云服务版本
  --associatedCloudServiceIds.[N]
    optional    array<string>    body    关联云服务部署信息ID列表
  --dataSource
    optional    string    body    数据来源
  --extendInfos.[N].key
    optional    string    body    键
  --extendInfos.[N].remark
    optional    string    body    描述
  --extendInfos.[N].value
    optional    string    body    值
  --id
    optional    string    body    ID
  --isLocal
    optional    boolean    body    是否本地
  --isRollback
    optional    boolean    body    是否用于回退
  --name
    optional    string    body    云服务名称
  --needDeleteExtendInfos.[N]
    optional    array<string>    body    需要删除的云服务扩展参数
  --nodeIds.[N]
    optional    array<string>    body    部署节点ID列表
  --nodeNames.[N]
    optional    array<string>    body    节点名称列表
  --regionCode
    optional    string    body    区域Code
  --regionId
    optional    string    body    区域ID
  --services.[N].components.[N].dataSource
    optional    string    body    数据来源
  --services.[N].components.[N].id
    optional    string    body    微服务Id, 不需要传递.
  --services.[N].components.[N].indexName
    optional    string    body    微服务索引。
  --services.[N].components.[N].name
    optional    string    body    微服务名称。
  --services.[N].components.[N].nodeIds.[N]
    optional    array<string>    body    部署节点ID列表；更新或创建云服务部署信息时，nodeNames或nodeIds不能同时为空，至少填一个
  --services.[N].components.[N].nodeNames.[N]
    optional    array<string>    body    微服务部署的节点名称，支持正则匹配；更新或创建云服务部署信息时，nodeNames或nodeIds不能同时为空，至少填一个
  --services.[N].components.[N].regionId
    optional    string    body    区域ID
  --services.[N].components.[N].schemaNodeIds.{*}
    optional    object    body    schema 与 关联的部署节点Id
  --services.[N].components.[N].schemaNodeNames.{*}
    optional    object    body    schema 与 关联的部署节点名称
  --services.[N].components.[N].version
    optional    string    body    微服务版本。
  --services.[N].dataSource
    optional    string    body    数据来源
  --services.[N].extendInfos.[N].key
    optional    string    body    键
  --services.[N].extendInfos.[N].remark
    optional    string    body    描述
  --services.[N].extendInfos.[N].value
    optional    string    body    值
  --services.[N].id
    optional    string    body    服务Id. 不需要传递
  --services.[N].indexName
    optional    string    body    服务索引名称。
  --services.[N].name
    optional    string    body    服务名称。
  --services.[N].regionId
    optional    string    body    区域ID
  --services.[N].version
    optional    string    body    服务版本。
  --systemLanguage
    optional    string    body    用户系统语言
  --timezone
    optional    string    body    云服务时区
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateCloudServiceV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateCloudServiceV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "associatedCloudServiceIds": [
      {}
    ],
    "dataSource": "value",
    "extendInfos": [
      {
        "key": "value",
        "remark": "value",
        "value": "value"
      }
    ],
    "id": "value",
    "indexName": "value",
    "isLocal": true,
    "isRollback": true,
    "name": "value",
    "needDeleteExtendInfos": [
      {}
    ],
    "nodeIds": [
      {}
    ],
    "nodeNames": [
      {}
    ],
    "regionCode": "value",
    "regionId": "value",
    "services": [
      {
        "components": [
          {
            "dataSource": "value",
            "id": "value",
            "indexName": "value",
            "name": "value",
            "nodeIds": [
              {}
            ],
            "nodeNames": [
              {}
            ],
            "regionId": "value",
            "schemaNodeIds": {
              "{*}": "value"
            },
            "schemaNodeNames": {
              "{*}": "value"
            },
            "version": "value"
          }
        ],
        "dataSource": "value",
        "extendInfos": [
          {
            "key": "value",
            "remark": "value",
            "value": "value"
          }
        ],
        "id": "value",
        "indexName": "value",
        "name": "value",
        "regionId": "value",
        "version": "value"
      }
    ],
    "systemLanguage": "value",
    "timezone": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateCloudServiceV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "C726DF8E2E8446FDA17D6D3B7C495DFF"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
