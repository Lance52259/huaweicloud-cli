# ShowEndpointRegion

查询region endpoint关联

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/endpoints/ecm/regions/cn-global-1"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/endpoints/{{endpoint_id}}/regions/{{region_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_id
    required    string    path    服务自己定义的id：比如nova、cinder等
  --region_id
    required    string    path    区域Id
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowEndpointRegion --cli-profile=profileName --endpoint_id=value --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "address": "xx.xx.xx.xx",
  "authConfig": "PKIToken",
  "endpointId": "ecs",
  "port": 9595,
  "regionId": "cn-global",
  "seqId": 47515627856124
}
```

## 常见错误码

该云服务暂无内置错误码数据。
