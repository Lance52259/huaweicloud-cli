# CreateCloudService

创建云服务部署信息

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
- 请求方式：`POST /rest/cmdb/v2/cloud-services`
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
  --extendInfos.[N].key
    optional    string    body    键
  --extendInfos.[N].remark
    optional    string    body    描述
  --extendInfos.[N].value
    optional    string    body    值
  --isLocal
    optional    boolean    body    是否本地
  --name
    optional    string    body    云服务名称
  --nodeIds.[N]
    optional    array<string>    body    部署节点ID列表
  --nodeNames.[N]
    optional    array<string>    body    节点名称列表
  --regionCode
    optional    string    body    区域Code
  --regionId
    optional    string    body    区域ID
  --systemLanguage
    optional    string    body    用户系统语言
  --timezone
    optional    string    body    云服务时区
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateCloudService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateCloudService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "associatedCloudServiceIds": [
      {}
    ],
    "extendInfos": [
      {
        "key": "value",
        "remark": "value",
        "value": "value"
      }
    ],
    "indexName": "value",
    "isLocal": true,
    "name": "value",
    "nodeIds": [
      {}
    ],
    "nodeNames": [
      {}
    ],
    "regionCode": "value",
    "regionId": "value",
    "systemLanguage": "value",
    "timezone": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateCloudService --cli-profile=profileName --cli-jsonInput=request.json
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
