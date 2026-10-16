# UpdateDomainQuotas

更新租户配额。
接口仅存量局点兼容，建议使用PUT /rest/vdc/v3.2/vdcs/{vdc_id}/quota 代替，vdc_id取domain下一级vdcId。
curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc-server/v3/domains/{domain_id}/quotas"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|90次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc-server/v3/domains/{{domain_id}}/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户id
  --services.[N].quotas.[N].az_id
    required    string    body    可用分区 ID。
  --services.[N].quotas.[N].cloud_infra_id
    required    string    body    资源池 ID。
  --services.[N].quotas.[N].parent_id
    required    string    body    父配额资源 ID。
  --services.[N].quotas.[N].quota_limit
    required    integer    body    配额。
  --services.[N].quotas.[N].region_id
    required    string    body    地域 ID。
  --services.[N].quotas.[N].resource_id
    required    string    body    资源 ID。
  --services.[N].service_id
    required    string    body    服务 ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateDomainQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateDomainQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "services": [
      {
        "quotas": [
          {
            "az_id": "value",
            "cloud_infra_id": "value",
            "parent_id": "value",
            "quota_limit": 1,
            "region_id": "value",
            "resource_id": "value"
          }
        ],
        "service_id": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateDomainQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
