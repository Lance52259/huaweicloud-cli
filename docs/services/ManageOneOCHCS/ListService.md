# ListService

查询云服务部署信息下的服务信息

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
- 请求方式：`GET /rest/cmdb/v3/cloud-services/{{id}}/services/{{indexNames}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    云服务标识，通过查询云服务信息接口获取该参数值
  --indexNames
    required    string    path    服务索引，多个用逗号分隔
  --regionId
    optional    string    query    区域标识，通过查询区域信息接口获取该参数值
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListService --cli-profile=profileName --id=value --indexNames=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "extendInfos": [
      {
        "key": "scale",
        "value": "30000VM"
      },
      {
        "key": "mainUri",
        "value": "xxxxx"
      }
    ],
    "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
    "indexName": "ECS_UI",
    "name": "ECS_UI_cn-region-1",
    "regionId": "011DCE6E38733FD39D4FA0758CD50D17",
    "version": "8.0.3"
  },
  {
    "extendInfos": [
      {
        "key": "scale",
        "value": "30000VM"
      },
      {
        "key": "mainUri",
        "value": "xxxxx"
      }
    ],
    "id": "DDDDDF8E2E8446FDA17D6D3B7C495DBB",
    "indexName": "API_COM",
    "name": "API_COM_cn-region-1",
    "regionId": "011DCE6E38733FD39D4FA0758CD50D17",
    "version": "8.0.3"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
