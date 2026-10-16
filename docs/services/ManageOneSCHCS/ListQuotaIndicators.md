# ListQuotaIndicators

查询系统支持的云服务配额规格列表。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://access{endpoint}/rest/vdc/v3.0/quotas/indicators?start=0&limit=10"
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
- 请求方式：`GET /rest/vdc/v3.0/quotas/indicators`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cloud_infra_type
    optional    string    query    资源池类型，长度在1-255之间，取值样例（"FUSION_CLOUD", "FC", "NFVI", "AWS", "Azure"）。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在1-2000之间。
  --name
    optional    string    query    指标名称，长度在1-255之间。
  --scene
    optional    string    query    应用场景，其中1为资源管理租户场景，0为VDC场景，长度在1-255之间。
  --start
    optional    integer    query    分页查询的起始位置，默认从0开始， 取值范围在0-2147483647之间。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListQuotaIndicators --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListQuotaIndicators --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cloud_infra_type": "value",
    "limit": 1,
    "name": "value",
    "scene": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListQuotaIndicators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota_indicators": [
    {
      "cloud_infra_type": "FUSION_CLOUD",
      "default_limit": 0,
      "description": "",
      "directive": "1",
      "display": "{\"zh_cn\":\"hcsc_net_sas\",\"en_us\":\"hcsc_net_sas\"}",
      "enabled": true,
      "endpoint_id": "evs",
      "id": "FA163EA5A9CD10500ACFF37F6B0507F9",
      "is_sla": false,
      "max": 2147483647,
      "min": 0,
      "name": "x86_business_type_01",
      "order_no": 0,
      "parent_id": null,
      "resource": null,
      "service_id": "evs",
      "service_name": "{\"en_us\":\"Elastic Volume Service\",\"zh_cn\":\"弹性云硬盘\"}",
      "unit": "{\"zh_cn\":\"GB\",\"en_us\":\"GB\"}"
    }
  ],
  "total": 253
}
```

## 常见错误码

该云服务暂无内置错误码数据。
