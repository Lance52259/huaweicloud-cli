# ListDomains

查询租户列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://{endpoint}/rest/vdc/v3.0/domains"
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
- 请求方式：`GET /rest/vdc/v3.0/domains`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --auth_type
    optional    string    query    租户认证类型，0：本地认证，1：SAML认证，2：LDAP认证，5：CAS认证，6：OAuth认证。
  --domain_id
    optional    string    query    租户 ID
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在0-1000之间，默认查询1000条
  --mfa_status
    optional    string    query    MFA状态
  --name
    optional    string    query    租户名称
  --sort_dir
    optional    string    query    升序或降序，desc：降序，asc：升序
  --sort_key
    optional    string    query    排序字段，默认按照create_at，支持名称，modify_at排序
  --start
    optional    integer    query    分页查询的起始位置，取值在0-2147483647之间，默认从0开始
  --tag_key
    optional    string    query    标签键
  --tag_value
    optional    string    query    标签值
  --type
    optional    string    query    租户类型
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListDomains --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListDomains --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "auth_type": "value",
    "domain_id": "value",
    "limit": 1,
    "mfa_status": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "tag_key": "value",
    "tag_value": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domains": [
    {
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
      "type": "DEFAULT",
      "update_at": "2023-10-25T15:30:00Z",
      "update_user": "admin"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
