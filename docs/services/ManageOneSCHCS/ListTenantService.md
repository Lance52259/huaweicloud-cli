# ListTenantService

查询VDC不使用的服务。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://access{endpoint}/rest/vdc/v3.1/vdcs/{vdc_id}/services"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|210次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --exact
    optional    boolean    query    精确匹配，枚举值：true和false，默认值：true。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListTenantService --cli-profile=profileName --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "related": {
    "regions": []
  },
  "unrelated": {
    "regions": [
      {
        "regionId": "cn-global-1",
        "services": [
          {
            "active": true,
            "catalog": "Computing",
            "catalogCss": "Computing",
            "catalogOrder": 1,
            "created": "2019-01-09 16:38:44",
            "defaultOpen": false,
            "description": "Elastic,scalable computing servers",
            "domainType": "BR",
            "endpoint": "https://127.0.0.1:31943/moecswebsite/#/ecs/manager/ecsList",
            "endpointScope": "global",
            "id": "nfviecs",
            "lastModified": "2019-01-09 16:38:44",
            "links": null,
            "name": "Elastic Cloud Server",
            "nonsupportRegion": "",
            "regionId": "cn-global-1",
            "seqId": 39,
            "serviceCss": "ecs",
            "serviceOrder": 70,
            "shortName": "ECS",
            "version": "1.0"
          }
        ]
      }
    ]
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
