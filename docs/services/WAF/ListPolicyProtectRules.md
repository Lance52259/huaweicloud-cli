# ListPolicyProtectRules

查询所有策略指定类型的防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/policy/{{rule_type}}/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_type
    required    string    path    **参数解释：**
    需要查询的规则类型
    **约束限制：**
    不涉及
    **取值范围：**
    - cc CC防护
    - custom 精准防护
    - whiteblackip 黑白名单
    - geoip 地理位置防护
    - ip-reputation 威胁情报
    - antitamper 防篡改
    - antileakage 防敏感信息泄露
    - ignore 全局白名单(原误报屏蔽)
    - privacy 隐私屏蔽
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --page
    optional    integer    query    **参数解释：**
    分页查询时，返回第几页数据
    **约束限制：**
    不涉及
    **取值范围：**
    page参数的实际有效范围取决于总数据量和pagesize的取值，不能大于总页数
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    分页查询时，每页包含的结果条数
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 总数据量]
    **默认取值：**
    1000
  --policyids
    optional    string    query    **参数解释：**
    策略id列表。策略id从"查询防护策略列表"(ListPolicy)接口获取，多个策略之间用“,”隔开
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListPolicyProtectRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListPolicyProtectRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "rule_type": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "page": 1,
    "pagesize": 1,
    "policyids": "value"
  }
}
```

```bash
hcloud WAF ListPolicyProtectRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    策略总数
  items.[N]
    array<object>    testetsttttt
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "action": {
        "category": "captcha"
      },
      "aging_time": 0,
      "conditions": [
        {
          "category": "url",
          "contents": [
            "/url"
          ],
          "logic_operation": "contain"
        }
      ],
      "description": "",
      "domain_aggregation": false,
      "id": "f88c5eabff9b4ff9ba6e7dd8e38128ba",
      "limit_num": 10,
      "limit_period": 60,
      "lock_time": 0,
      "mode": 1,
      "name": "test",
      "policyid": "d471eef691684f1c8d7784532fd8f4bd",
      "producer": 1,
      "region_aggregation": false,
      "status": 1,
      "tag_type": "ip",
      "timestamp": 1678873040603,
      "total_num": 0,
      "unaggregation": false
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
