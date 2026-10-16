# ListTenantAgencies

查询租户支持云服务的委托列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.0/tenant-agencies?vdc_id=3081fc10-b065-4103-aeee-9e40d00fa008"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/tenant-agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    query    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --agency_type
    optional    string    query    委托类型。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListTenantAgencies --cli-profile=profileName --vdc_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agencies": [
    {
      "agency_type": null,
      "create_time": "2023-06-13 06:11:31.0",
      "description": "",
      "display_name": "",
      "domain_id": "domainId",
      "duration": "",
      "expire_time": null,
      "iam_id": null,
      "id": "22f9c5ae609c4c5dace2a1f7c8019431",
      "name": "agency-test",
      "roles": "[\"vdc_adm\"]",
      "trust_domain_id": "trustDomainId",
      "trust_domain_name": "trustDomainName",
      "trust_service_name": "{}",
      "vdc_id": "vdcId"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
