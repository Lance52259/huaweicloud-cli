# ShowTenantAgency

查询租户支持的云服务委托详情。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.0/tenant-agencies/agency-detail"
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
- 请求方式：`GET /rest/vdc/v3.0/tenant-agencies/agency-detail`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_id
    optional    string    query    委托ID。若根据委托ID查询，该参数为必传参数。
  --agency_name
    optional    string    query    委托名称。若根据委托名称查询，该参数为必传参数。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowTenantAgency --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_type": "saphana",
  "create_time": "2024-01-16 12:41:43.0",
  "description": "create Agency test cksMD",
  "display_name": "tenant_agency_imLXR",
  "domain_id": "adb4ece2db7b4eaab149693fc16db3f0",
  "duration": "FOREVER",
  "expire_time": null,
  "iam_id": "d619bd8b-3d0d-4fc1-8b0d-909928126690",
  "id": "f09be972ca1c4a9a9ee715e2b5e36916",
  "name": "xxx",
  "roles": "[\"readonly\"]",
  "trust_domain_id": "de5f1d27fe1d4b00b13018f2e698d8c9",
  "trust_domain_name": "xxx",
  "trust_service_name": "{\"en_US\":\"Elastic Cloud Server\",\"zh_CN\":\"弹性云服务器\"}",
  "vdc_id": "79764567-17b9-4cf4-a225-6fdb6cfabc58"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
