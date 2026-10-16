# BatchUpdateCustomRules

批量更新精准防护规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/rule/custom/batch-update`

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
    规则id数组，包含当前防护策略下的单个精准防护规则id，您可以通过调用查询精准防护规则列表（ListCustomRules）获取规则id
    **约束限制：**
    单条规则ID
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action.category
    optional    string    body    操作类型。 
     - block：拦截
     - pass：放行 
     - log：仅记录
  --action.followed_action_id
    optional    string    body    攻击惩罚规则id，只有当category参数值为block时才可配置该参数
  --action_mode
    optional    boolean    body    预留参数，可忽略。
  --conditions.[N].category
    optional    string    body    字段类型。可选值为：url、user-agent、ip、params、cookie、referer、header、request_line、method、reqeust
  --conditions.[N].contents.[N]
    optional    array<string>    body    条件匹配的内容
  --conditions.[N].index
    optional    string    body    子字段：
     - 字段类型为url、user-agent、ip、refer、request_line、method、reqeust时，不需要传index参数  
     - 字段类型为params、header、cookie并且子字段为自定义时，index的值为自定义子字段
  --conditions.[N].logic_operation
    optional    string    body    条件匹配逻辑
  --conditions.[N].value_list_id
    optional    string    body    引用表id。
  --description
    optional    string    body    规则描述
  --name
    optional    string    body    规则名称
  --priority
    optional    integer    body    执行该规则的优先级，值越小，优先级越高，值相同时，规则创建时间早，优先级越高。取值范围：0到65535。
  --producer
    optional    integer    body    规则创建对象，该参数为预留参数，用于后续功能扩展，当前请用户忽略该参数
  --start
    optional    integer    body    精准防护规则生效的起始时间戳（秒）。当time=true，才会返回该参数。
  --status
    optional    integer    body    **参数解释：**
    规则状态标识，用于指定规则的启用或关闭状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：关闭
     - 1：开启
    **默认取值：**
    不涉及
  --terminal
    optional    integer    body    精准防护规则生效的终止时间戳（秒）。当time=true，才会返回该参数。
  --time
    optional    boolean    body    精准防护规则生效时间: 
    - false：表示该规则立即生效
    - true：表示自定义生效时间
```

## 请求示例

1. 执行 `hcloud WAF BatchUpdateCustomRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchUpdateCustomRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": {
      "category": "value",
      "followed_action_id": "value"
    },
    "action_mode": true,
    "conditions": [
      {
        "category": "value",
        "contents": [
          {}
        ],
        "index": "value",
        "logic_operation": "value",
        "value_list_id": "value"
      }
    ],
    "description": "value",
    "name": "value",
    "policy_rule_ids": [
      {
        "policy_id": "value",
        "rule_ids": [
          {}
        ]
      }
    ],
    "priority": 1,
    "producer": 1,
    "start": 1,
    "status": 1,
    "terminal": 1,
    "time": true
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
hcloud WAF BatchUpdateCustomRules --cli-profile=profileName --cli-jsonInput=request.json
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
