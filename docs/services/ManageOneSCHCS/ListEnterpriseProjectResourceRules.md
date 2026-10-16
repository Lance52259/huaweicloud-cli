# ListEnterpriseProjectResourceRules

根据配额单元id查询资源规则。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.2/enterprise-projects/{enterprise_project_id}/resource-rules"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|270次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}/resource-rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    quota unit id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --is_contain_eps
    optional    boolean    query    资源规则是否包含eps。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListEnterpriseProjectResourceRules --cli-profile=profileName --enterprise_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_rules": {
    "description": "description",
    "domain_id": "domain_id",
    "id": "id",
    "name": "name",
    "regions": [
      ""
    ],
    "type": "project",
    "vdc_id": "vdc_id",
    "vdc_name": "vdc_name"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
