# DeleteEpsResourceRules

删除配额单元关联的资源规则。

curl调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X DELETE -d "{json}" "https://ip:port/rest/vdc/v3.2/enterprise-projects/{enterprise_project_id}/resource-rules/{resource_rule_id}"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|150次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/vdc/v3.2/enterprise-projects/{{enterprise_project_id}}/resource-rules/{{resource_rule_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    required    string    path    配额单元ID，只能包含小写字母、数字、中划线，长度在1-36之间。
  --resource_rule_id
    required    string    path    资源规则ID，只能包含小写字母、数字、中划线，长度在1-36之间。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteEpsResourceRules --cli-profile=profileName --enterprise_project_id=value --resource_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
