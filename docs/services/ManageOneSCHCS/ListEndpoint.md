# ListEndpoint

'查询所有endpoint，当带有region参数时返回当前region下的endpoints及全局的endpoints（endpointScope为global），当不带region时，反馈所有的endpoint列表'

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/endpoints?region=ap-sg"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/endpoints`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    指定语言，英文为en-us，中文为zh-cn，默认为zh-cn
  --id
    optional    string    query    查询当前ID对应的endpoint
  --limit
    optional    integer    query    limit参数表示一次查询多少条记录
  --region
    optional    string    query    查询当前region下的endpoint
  --start
    optional    integer    query    分页查询的起始位置，默认从0开始。
  --vdc_id
    optional    string    query    查询当前VDC支持的endpoint
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListEndpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "region": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "active": true,
      "catalog": "Compute",
      "catalogCss": "Computing",
      "catalogOrder": 1,
      "created": "2016-02-03 21:26:27",
      "defaultOpen": false,
      "description": "ecs description",
      "domainType": "vmall",
      "endpoint": "https://{endpoint}/ecm/#/ecs/manager/vmList",
      "endpointScope": "endpoint",
      "id": "ecs",
      "lastModified": "2016-02-03 21:26:27",
      "links": [
        {
          "href": "https://{endpoint}/ecm/#/ecs/createVm",
          "key": "ecm",
          "seqId": 450,
          "text": "buy",
          "type": "endpoint"
        }
      ],
      "name": "ecs01",
      "regionId": "ap-sg",
      "seqId": 3,
      "serviceCss": "ecm",
      "serviceOrder": 10,
      "shortName": "ecs",
      "version": "v1.0",
      "visible": true
    },
    {
      "active": true,
      "catalog": "Storage",
      "catalogCss": "Storage",
      "catalogOrder": 1,
      "created": "2016-02-03 21:26:27",
      "defaultOpen": false,
      "description": "evs description",
      "domainType": "vmall",
      "endpoint": "https://{endpoint}/ecm/#/ecs/manager/volumelist",
      "endpointScope": "endpoint",
      "id": "dbs",
      "lastModified": "2016-02-03 21:26:27",
      "links": [
        {
          "href": "https://{endpoint}/ecm/#/evs/manager/volumelist",
          "key": "dbs",
          "seqId": 450,
          "text": "dashboard",
          "type": "endpoint"
        }
      ],
      "name": "evs01",
      "regionId": "ap-sg",
      "seqId": 3,
      "serviceCss": "dbs",
      "serviceOrder": 10,
      "shortName": "dbs",
      "version": "v1.0",
      "visible": true
    }
  ],
  "total": 8
}
```

## 常见错误码

该云服务暂无内置错误码数据。
