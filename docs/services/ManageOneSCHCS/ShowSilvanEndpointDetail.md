# ShowSilvanEndpointDetail

'根据endpoint seq_id获取endpoint详情'

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/endpoints/{seq_id}"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/endpoints/{{seq_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --seq_id
    required    integer    path    需要查询的endpoint的seq_id
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowSilvanEndpointDetail --cli-profile=profileName --seq_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active": true,
  "catalog": "Compute",
  "catalogId": 1,
  "catalogOrder": 1,
  "created": "2016-05-31 16:01:11",
  "defaultOpen": false,
  "description": "Elastic Cloud Server",
  "domainType": "BR",
  "endpoint": "https://{endpoint}/ecm/#/ecs/manager/vmList",
  "id": "ecm",
  "lastModified": "2016-05-31 16:01:11",
  "links": [
    {
      "domainType": "BR",
      "href": "https://{endpoint}/ecm/#/ecs/createVm",
      "key": "ecm",
      "seqId": 71,
      "text": "buy",
      "type": "endpoint"
    },
    {
      "domainType": "BR",
      "href": "https://{endpoint}/ecm/#/ecs/manager/vmList",
      "key": "ecm",
      "seqId": 74,
      "text": "detail",
      "type": "endpoint"
    }
  ],
  "locale": "en-us",
  "name": "Elastic Cloud Server",
  "regionId": "ap-sg",
  "seq_id": 244,
  "serviceCss": "ecm",
  "serviceOrder": 1,
  "shortName": "ECS",
  "version": "1.0",
  "visible": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。
