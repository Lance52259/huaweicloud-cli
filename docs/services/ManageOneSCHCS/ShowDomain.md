# ShowDomain

查询租户详情。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://{endpoint}/rest/vdc/v3.0/domains/85251d1f2ced4bda8d84ca62eeb2bbb0"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/domains/{{domain_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户 ID
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowDomain --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": {
    "create_at": "2023-10-25T15:30:00Z",
    "create_user": "admin",
    "description": "This is a test tenant.",
    "extra": {
      "manager": "xxx"
    },
    "id": "e19554e8fe4d426f9fd4566e07bceb70",
    "ldap_id": "",
    "mfa_status": false,
    "name": "example_tenant",
    "status": "0",
    "tags": [
      {
        "name": "tag1"
      }
    ],
    "third_type": "0",
    "trust_domains": {
      "agency_id": "9c817b6f5aee45979fd3f0ae46f1cd82",
      "agency_name": "agencyName",
      "description": "description",
      "domain_id": "e19554e8fe4d426f9fd4566e07bceb70",
      "domain_name": "domainName",
      "manager": "manager",
      "mfa_status": false,
      "third_type": "0"
    },
    "type": "DEFAULT",
    "update_at": "2023-10-25T15:30:00Z",
    "update_user": "admin"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
