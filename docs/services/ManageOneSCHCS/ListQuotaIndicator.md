# ListQuotaIndicator

查询云服务配额指标列表。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -X GET "https://access{endpoint}/rest/vdc/v3.0/quotas/indicators?start=0&limit=10"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|210次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.1/quotas/indicators`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    optional    string    query    租户ID，仅返回当前租户下支持的配额项。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围在1-2000之间，默认值2000。
  --region_id
    optional    string    query    地域ID，仅返回当前地域下支持的配额项。
  --start
    optional    integer    query    分页查询的起始位置，默认从0开始， 取值范围在0-2147483647之间。
    Indicates the tenant ID based on which quota items are queried.
  --vdc_id
    optional    string    query    VDC ID，进返回当前VDC ID支持的配额项。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListQuotaIndicator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListQuotaIndicator --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_id": "value",
    "limit": 1,
    "region_id": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListQuotaIndicator --cli-profile=profileName --cli-jsonInput=request.json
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
      "az_id": "",
      "az_name": null,
      "cloud_infra_id": "FUSION_CLOUD_arm-hcsb-1",
      "cloud_infra_name": "OpenStack_arm-hcsb-1",
      "cloud_infra_type": "FUSION_CLOUD",
      "data_type": "1",
      "default_limit": 0,
      "description": "",
      "directive": "0",
      "display": "{\"en_us\":\"AstroZero\",\"zh_cn\":\"Astro轻应用应用运行\"}",
      "enabled": true,
      "endpoint_id": "appcube",
      "global_level": false,
      "id": "30427665EB0F4505B5289579060246DB",
      "is_sla": false,
      "max": 20,
      "min": 0,
      "name": "appcube_instance",
      "order_no": 3,
      "parent": "appcube_instance",
      "parent_id": "30427665EB0F4505B5289579060246DB",
      "region_id": "arm-hcsb-1",
      "region_name": "{\"en_us\":\"B环境ARM\",\"zh_cn\":\"B环境ARM\"}",
      "resource": null,
      "service_id": "appcube",
      "service_name": "{\"en_us\":\"Astro Zero\",\"zh_cn\":\"Astro轻应用 Astro Zero\"}",
      "unit": "{\"en_us\":\"set\",\"zh_cn\":\"套\"}",
      "withholding": true
    }
  ],
  "total": 184
}
```

## 常见错误码

该云服务暂无内置错误码数据。
