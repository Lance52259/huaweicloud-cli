# ListVdcQuota

查询vdc配额。
curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.2/vdcs/{vdc_id}/quotas"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|2500ms|
|TP99.9请求时延|5000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/vdcs/{{vdc_id}}/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC ID。
  --az_id
    optional    string    query    按照az查询。
  --cloud_infra_id
    optional    string    query    资源池标识。
  --limit
    optional    integer    query    限制每页显示的条目数量，最小值：1，最大值：3 ，默认值：3。
  --region_id
    optional    string    query    按照指定区域查询。
  --service_id
    optional    string    query    按照服务类型查询。
  --start
    optional    integer    query    分页查询的起始位置，最小值：0 ，最大值：2147483647 ，默认值：0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListVdcQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVdcQuota --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "az_id": "value",
    "cloud_infra_id": "value",
    "limit": 1,
    "region_id": "value",
    "service_id": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListVdcQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "services": [
    {
      "quotas": [
        {
          "az_id": "fsp106.type1",
          "az_name": "xxx",
          "cloud_infra_id": "FUSION_CLOUD_cn-global-1",
          "cloud_infra_name": "OpenStack_cn-global-1",
          "current_quota_allocated": -1,
          "current_quota_left": -1,
          "description": "",
          "down_quota_allocated": 0,
          "down_quota_used": 0,
          "parent_id": "publicIp",
          "quota_allocated": 0,
          "quota_left": -1,
          "quota_limit": 10,
          "quota_used": 10,
          "region_id": "cn-global-1",
          "region_name": "{\"zh_cn\":\"华北\",\"en_us\":\"华北\"}",
          "resource_id": "publicIp",
          "resource_name": "{\"zh_cn\":\"弹性IP\",\"en_us\":\"Elastic IP Addresses\"}",
          "unit": "{\"zh_cn\":\"个\",\"en_us\":\"\"}"
        },
        {
          "az_id": "fsp106.type1",
          "az_name": "xxx",
          "cloud_infra_id": "FUSION_CLOUD_cn-global-1",
          "cloud_infra_name": "OpenStack_cn-global-1",
          "current_quota_allocated": -1,
          "current_quota_left": -1,
          "description": "",
          "down_quota_allocated": 0,
          "down_quota_used": 0,
          "parent_id": "loadbalancer",
          "quota_allocated": 0,
          "quota_left": -1,
          "quota_limit": 50,
          "quota_used": 10,
          "region_id": "cn-global-1",
          "region_name": "{\"zh_cn\":\"华北\",\"en_us\":\"华北\"}",
          "resource_id": "loadbalancer",
          "resource_name": "{\"zh_cn\":\"弹性负载均衡\",\"en_us\":\"Elastic Load Balancers\"}",
          "unit": "{\"zh_cn\":\"个\",\"en_us\":\"\"}"
        }
      ],
      "service_id": "vpc",
      "service_name": "{\"zh_cn\":\"虚拟私有云\",\"en_us\":\"Virtual Private Cloud\"}"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
