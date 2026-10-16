# BatchDeleteRules

批量删除规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/{{rule_type}}/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_type
    required    string    path    **参数解释：**
    需要删除的规则类型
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
  --policy_rule_ids.[N].policy_id
    required    string    body    **参数解释：**
    策略id，唯一标识一条防护策略.策略id从"查询防护策略列表"(ListPolicy)接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --policy_rule_ids.[N].rule_ids.[N]
    required    array<string>    body    **参数解释：**
    规则id数组，包含当前防护策略下的单个规则id，通过ListGeoipRule接口获取规则id
    **约束限制：**
    单条规则ID
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF BatchDeleteRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchDeleteRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy_rule_ids": [
      {
        "policy_id": "value",
        "rule_ids": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "rule_type": "value"
  }
}
```

```bash
hcloud WAF BatchDeleteRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_rule_ids.[N].policy_id
    string    **参数解释：**
    策略id，唯一标识一条防护策略
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  policy_rule_ids.[N].rule_ids.[N]
    array<string>    **参数解释：**
    规则id数组，返回当前防护策略下的多条规则ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_rule_ids": [
    {
      "policy_id": "4a34899ab17a4811a6da57742f69135a",
      "rule_ids": [
        "ed37d85a925d469bb01986d06291d15f",
        "a29c412353594920bfe1bf8a799f7b5a"
      ]
    }
  ]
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
