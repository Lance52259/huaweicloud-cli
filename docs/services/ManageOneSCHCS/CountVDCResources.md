# CountVDCResources

查询VDC资源概览。

curl命令调用示例:
```
curl -i -H "Accept: application/json"  -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/capacity/113f4394-2f54-472f-b03f-aacbd98f9cb4/statics?inherit=true"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/capacity/{{vdc_id}}/statics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC ID，只能包含小写字母、数字、中划线，长度在1-64之间。
  --inherit
    required    boolean    query    是否包含子集VDC资源统计信息，当需要统计子集VDC资源时该值为true(仅限一级VDC ID)，否则为false。
  --cloud_infra_type
    optional    string    query    资源池类型。
```

## 请求示例

```bash
hcloud ManageOneSCHCS CountVDCResources --cli-profile=profileName --vdc_id=value --inherit=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statics": [
    {
      "cloud_infra_type": "FUSION_CLOUD",
      "resources": [
        {
          "resource": "cores",
          "toatl": 20000,
          "used": 0
        },
        {
          "resource": "instances",
          "toatl": 100000,
          "used": 0
        },
        {
          "resource": "ram",
          "toatl": 400000,
          "used": 0
        }
      ],
      "service_id": "ECS"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
