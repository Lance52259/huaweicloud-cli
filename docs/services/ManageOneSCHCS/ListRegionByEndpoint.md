# ListRegionByEndpoint

查询region endpoint关联

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/endpoints/ecs/regions"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/endpoints/{{endpoint_id}}/regions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_id
    required    string    path    服务id，由大小写英文字符、数字、“-”组成，长度范围1~255
  --auth_mode
    optional    boolean    query    指定是否返回authConfig字段，auth_mode为true时返回authConfig，否则不返回
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListRegionByEndpoint --cli-profile=profileName --endpoint_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "regionEndpoints": [
    {
      "address": "xx.xx.xx.xx",
      "authConfig": "PKIToken",
      "endpointId": "nova",
      "port": 8443,
      "regionId": "cn-east-sd",
      "seqId": 1
    },
    {
      "address": "xx.xx.xx.xx",
      "authConfig": "PKITokenSMSCompatible",
      "endpointId": "cinder",
      "port": 7665,
      "regionId": "cn-west-hn",
      "seqId": 2
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
