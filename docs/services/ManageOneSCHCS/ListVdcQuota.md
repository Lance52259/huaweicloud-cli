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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListVdcQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVdcQuota --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListVdcQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
