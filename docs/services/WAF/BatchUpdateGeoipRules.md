# BatchUpdateGeoipRules

批量修改地理位置访问控制规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/geoip/batch-update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --geoip
    optional    string    body    **参数解释：**
    地理位置，指定需要控制的地域（如省份、城市编码，多个用|分隔）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --name
    optional    string    body    **参数解释：**
    规则名称，标识地理位置访问控制规则的名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --status
    optional    integer    body    **参数解释：**
    规则状态，控制地理位置访问控制规则的启用/禁用（如1表示启用，0表示禁用）
    **约束限制：**
    不涉及
    **取值范围：**
    - 0
    - 1
    **默认取值：**
    不涉及
  --white
    optional    integer    body    **参数解释：**
    放行或者拦截，1表示放行指定地理位置，2表示拦截指定地理位置
    **约束限制：**
    不涉及
    **取值范围：**
    - 1
    - 2
    
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF BatchUpdateGeoipRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchUpdateGeoipRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "geoip": "value",
    "name": "value",
    "policy_rule_ids": [
      {
        "policy_id": "value",
        "rule_ids": [
          {}
        ]
      }
    ],
    "status": 1,
    "white": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF BatchUpdateGeoipRules --cli-profile=profileName --cli-jsonInput=request.json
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
        "ed37d85a925d469bb01986d06291d15f"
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
