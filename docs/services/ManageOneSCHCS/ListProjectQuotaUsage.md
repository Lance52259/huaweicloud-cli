# ListProjectQuotaUsage

查询资源空间配额使用量。
curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.2/projects/{project_id}/quotas"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|240次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/projects/{{project_id}}/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    限制每页显示的条目数量，最小值：1，最大值：3 ，默认值：3。
  --start
    optional    integer    query    分页查询的起始位置，最小值：0 ，最大值：2147483647 ，默认值：0。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListProjectQuotaUsage --cli-profile=profileName --project_id=value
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
          "current_quota_allocated": 0,
          "current_quota_left": 0,
          "down_quota_allocated": 0,
          "down_quota_used": 0,
          "parent_id": "publicIp",
          "quota_allocated": 0,
          "quota_left": 0,
          "quota_limit": 0,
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
          "current_quota_allocated": 0,
          "current_quota_left": 0,
          "down_quota_allocated": 0,
          "down_quota_used": 0,
          "parent_id": "loadbalancer",
          "quota_allocated": 0,
          "quota_left": 0,
          "quota_limit": 0,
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
