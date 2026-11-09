# UpdateBotMTenantPolicy

更新BOTM策略(用户标识)

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/bot-manager`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    policyid
  --scenario_annotations.[N].request_inspection.email
    optional    string    body    邮箱字段路径（可选）
  --scenario_annotations.[N].request_inspection.password
    optional    string    body    密码字段路径
  --scenario_annotations.[N].request_inspection.payload_type
    optional    string    body    请求的 Payload 类型（JSON/FORM_URLENCODED）
  --scenario_annotations.[N].request_inspection.phone
    optional    string    body    手机号字段路径（可选）
  --scenario_annotations.[N].request_inspection.username
    optional    string    body    用户名字段路径
  --scenario_annotations.[N].response_inspection.component_type
    optional    string    body    响应中表明成功或失败的组件（JSON/STATUS_CODE）
  --scenario_annotations.[N].response_inspection.fail.[N]
    optional    array<string>    body    失败响应判定（可选）
  --scenario_annotations.[N].response_inspection.json_path
    optional    string    body    JSON 路径（JSON时必选）
  --scenario_annotations.[N].response_inspection.success.[N]
    optional    array<string>    body    成功响应判定（可选）
  --scenario_annotations.[N].scenario_type
    optional    string    body    场景类型（LOGIN/REGISTER/CUSTOM）
  --scenario_annotations.[N].url_match.operator
    optional    string    body    匹配算子（EQUAL/CONTAIN）
  --scenario_annotations.[N].url_match.value
    optional    string    body    匹配值（URL 或 URL 片段）
  --user_tag.match_field
    optional    string    body    -
  --user_tag.match_field_index
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF UpdateBotMTenantPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateBotMTenantPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "scenario_annotations": [
      {
        "request_inspection": {
          "email": "string",
          "password": "string",
          "payload_type": "JSON",
          "phone": "string",
          "username": "string"
        },
        "response_inspection": {
          "component_type": "JSON",
          "fail": [
            {}
          ],
          "json_path": "string",
          "success": [
            {}
          ]
        },
        "scenario_type": "LOGIN",
        "url_match": {
          "operator": "EQUAL",
          "value": "string"
        }
      }
    ],
    "user_tag": {
      "match_field": "string",
      "match_field_index": "string"
    }
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF UpdateBotMTenantPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    **参数解释：**
    策略Id，关联BotM规则的防护策略唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  tenant_id
    string    **参数解释：**
    租户Id，当前BotM规则所属的租户唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].id
    integer    **参数解释：**
    规则ID，唯一标识当前BotM规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].name
    string    **参数解释：**
    规则名称，用于标识当前BotM规则的名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].description
    string    **参数解释：**
    规则描述，对当前BotM规则的功能说明。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].features.[N]
    array<string>    **参数解释：**
    规则列表，当前BotM规则包含的具体检测特征。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].category
    integer    **参数解释：**
    规则所属类别，标识规则的一级分类（如0表示基础检测类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].sub_category
    integer    **参数解释：**
    规则所属子类别，标识规则的二级分类（如0表示已知Bot子类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].defense_action
    integer    **参数解释：**
    规则对应的防护动作，标识触发规则后执行的动作（如0表示放行）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].created_time
    integer    **参数解释：**
    规则创建的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].modified_time
    integer    **参数解释：**
    规则更新的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  known_bot_detection.[N].status
    boolean    **参数解释：**
    规则目前是否被启用（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  known_bot_detection.[N].interaction_confidence
    integer    **参数解释：**
    交互置信度，标识主动交互检测的置信度阈值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].id
    integer    **参数解释：**
    规则ID，唯一标识当前BotM规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].name
    string    **参数解释：**
    规则名称，用于标识当前BotM规则的名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].description
    string    **参数解释：**
    规则描述，对当前BotM规则的功能说明。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].features.[N]
    array<string>    **参数解释：**
    规则列表，当前BotM规则包含的具体检测特征。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].category
    integer    **参数解释：**
    规则所属类别，标识规则的一级分类（如0表示基础检测类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].sub_category
    integer    **参数解释：**
    规则所属子类别，标识规则的二级分类（如0表示已知Bot子类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].defense_action
    integer    **参数解释：**
    规则对应的防护动作，标识触发规则后执行的动作（如0表示放行）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].created_time
    integer    **参数解释：**
    规则创建的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].modified_time
    integer    **参数解释：**
    规则更新的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  transparent_detection.[N].status
    boolean    **参数解释：**
    规则目前是否被启用（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  transparent_detection.[N].interaction_confidence
    integer    **参数解释：**
    交互置信度，标识主动交互检测的置信度阈值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.id
    integer    **参数解释：**
    规则ID，唯一标识当前BotM规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.name
    string    **参数解释：**
    规则名称，用于标识当前BotM规则的名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.description
    string    **参数解释：**
    规则描述，对当前BotM规则的功能说明。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.features.[N]
    array<string>    **参数解释：**
    规则列表，当前BotM规则包含的具体检测特征。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.category
    integer    **参数解释：**
    规则所属类别，标识规则的一级分类（如0表示基础检测类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.sub_category
    integer    **参数解释：**
    规则所属子类别，标识规则的二级分类（如0表示已知Bot子类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.defense_action
    integer    **参数解释：**
    规则对应的防护动作，标识触发规则后执行的动作（如0表示放行）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.created_time
    integer    **参数解释：**
    规则创建的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.modified_time
    integer    **参数解释：**
    规则更新的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.rule.status
    boolean    **参数解释：**
    规则目前是否被启用（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  behavior_detection.rule.interaction_confidence
    integer    **参数解释：**
    交互置信度，标识主动交互检测的置信度阈值。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.defense_strategy.low.threshold
    integer    **参数解释：**
    该防护等级对应的分数门限，触发当前防护等级的风险分数阈值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.defense_strategy.low.defense_action
    integer    **参数解释：**
    该防护等级对应的防护动作ID，如101表示拦截、102表示放行等
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.defense_strategy.medium.threshold
    integer    **参数解释：**
    该防护等级对应的分数门限，触发当前防护等级的风险分数阈值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.defense_strategy.medium.defense_action
    integer    **参数解释：**
    该防护等级对应的防护动作ID，如101表示拦截、102表示放行等
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.defense_strategy.high.threshold
    integer    **参数解释：**
    该防护等级对应的分数门限，触发当前防护等级的风险分数阈值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  behavior_detection.defense_strategy.high.defense_action
    integer    **参数解释：**
    该防护等级对应的防护动作ID，如101表示拦截、102表示放行等
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  traffic_detection_conditions.[N].id
    string    **参数解释：**
    Id，唯一标识当前流量检测条件。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  traffic_detection_conditions.[N].match_field
    string    **参数解释：**
    匹配字段（类别），标识流量筛选的字段类型（如url表示URL路径）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  traffic_detection_conditions.[N].match_field_index
    string    **参数解释：**
    子字段，匹配字段的细分维度（如无则不填）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  traffic_detection_conditions.[N].logical_operator
    string    **参数解释：**
    逻辑运算符，标识匹配条件的逻辑关系（如contain表示包含）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  traffic_detection_conditions.[N].match_contents.[N]
    array<string>    **参数解释：**
    匹配内容，符合筛选条件的具体值列表（如特定URL路径）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  traffic_detection_conditions.[N].value_list_res
    string    **参数解释：**
    引用表Id，关联预设的匹配内容列表ID（如无则不填）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].id
    integer    **参数解释：**
    规则ID，唯一标识当前BotM规则。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].name
    string    **参数解释：**
    规则名称，用于标识当前BotM规则的名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].description
    string    **参数解释：**
    规则描述，对当前BotM规则的功能说明。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].features.[N]
    array<string>    **参数解释：**
    规则列表，当前BotM规则包含的具体检测特征。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].category
    integer    **参数解释：**
    规则所属类别，标识规则的一级分类（如0表示基础检测类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].sub_category
    integer    **参数解释：**
    规则所属子类别，标识规则的二级分类（如0表示已知Bot子类）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].defense_action
    integer    **参数解释：**
    规则对应的防护动作，标识触发规则后执行的动作（如0表示放行）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].created_time
    integer    **参数解释：**
    规则创建的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].modified_time
    integer    **参数解释：**
    规则更新的时间，时间戳（毫秒级）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  interactive_detection.[N].status
    boolean    **参数解释：**
    规则目前是否被启用（true表示启用，false表示禁用）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    true
  interactive_detection.[N].interaction_confidence
    integer    **参数解释：**
    交互置信度，标识主动交互检测的置信度阈值。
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
  "behavior_detection": {
    "defense_strategy": {
      "high": {
        "defense_action": 0,
        "threshold": 0
      },
      "low": {
        "defense_action": 0,
        "threshold": 0
      },
      "medium": {
        "defense_action": 0,
        "threshold": 0
      }
    },
    "rule": {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
      "status": true,
      "sub_category": 0
    }
  },
  "interactive_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
      "status": true,
      "sub_category": 0
    }
  ],
  "known_bot_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
      "status": true,
      "sub_category": 0
    }
  ],
  "policy_id": "string",
  "tenant_id": "string",
  "traffic_detection_conditions": [
    {
      "id": "",
      "logical_operator": "contain",
      "match_contents": [
        "aa"
      ],
      "match_field": "url",
      "match_field_index": "string",
      "value_list_res": "55454"
    }
  ],
  "transparent_detection": [
    {
      "category": 0,
      "created_time": 0,
      "defense_action": 0,
      "description": "example_botm_desc",
      "features": [
        "string"
      ],
      "id": 0,
      "interaction_confidence": 0,
      "modified_time": 0,
      "name": "example_botm",
      "status": true,
      "sub_category": 0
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
