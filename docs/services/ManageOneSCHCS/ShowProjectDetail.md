# ShowProjectDetail

查询资源空间详情。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.1/projects/b0d6548437db4bc58eebbf83d812fed1"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|1200次/分钟|
|吞吐量|200次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.1/projects/{{project_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    optional    string    query    service 标识，长度1-255之间。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowProjectDetail --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project": {
    "attachment_id": null,
    "attachment_name": null,
    "attachment_size": 0,
    "contract_number": null,
    "create_user_id": "3f148cde03b04789a51a4ae5c914a414",
    "create_user_name": "bss_admin",
    "description": "",
    "display_name": "a",
    "domain_id": "cbebd8695e07400d97afedf2a1e96fd9",
    "enabled": true,
    "iam_project_name": "a",
    "id": "324a386213b341d28c1860c3a62e718b",
    "is_shared": false,
    "is_support_hws_service": false,
    "name": "a",
    "owner_id": null,
    "owner_name": null,
    "quota_unit_id": "xxx",
    "region_name": null,
    "regions": [],
    "tenant_id": "2eee1435-7074-4a55-83e6-3e14b62f5c20",
    "tenant_name": "CodeCheck_zts",
    "tenant_type": "vdc"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
