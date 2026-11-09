# CreateAiGuardRule

添加AI护栏规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aiguard/{{policy_id}}/llmrules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释：**
    策略ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --detect_type
    optional    string    query    **参数解释：**
    检测类型
    **约束限制：**
    不涉及
    **取值范围：**
    text(文本), image(图片)
    **默认取值：**
    不涉及
  --name
    required    string    body    规则名称
  --abuse_config.scope.type
    optional    string    body    统计范围类型。all_users: 所有用户, single_user: 单个用户
  --abuse_config.scope.user_identifier
    optional    string    body    用户标识字段名，当前支持extra.end_user
  --abuse_config.threshold.conditions.[N].dimension
    optional    string    body    算力消耗统计维度。input: 仅输入, output: 仅输出, input_output: 输入+输出。call_count仅支持input
  --abuse_config.threshold.conditions.[N].metric
    optional    string    body    阈值指标类型。call_count: 调用次数, char_count: 字符数
  --abuse_config.threshold.conditions.[N].value
    optional    integer    body    阈值数值，必须大于0；call_count最大1000000，char_count最大100000000000000
  --abuse_config.threshold.time_window_seconds
    optional    integer    body    统计时间窗口（秒），最大86400（1天）
  --action.category
    optional    string    body    动作分类，可选：log(仅记录), block(拦截),desensitize(脱敏)
  --custom_answers_id
    optional    string    body    自定义代答库ID（可选，当action.category=block时有效）
  --custom_answers_name
    optional    string    body    自定义代答库名称（可选，当action.category=block时有效，与custom_answers_id对应）
  --description
    optional    string    body    规则描述，最大长度1024
  --detect_labels.compliance_labels.[N]
    optional    array<string>    body    合规检测标签列表
  --detect_labels.immunity_lexicon_labels.[N]
    optional    array<string>    body    豁免词库标签列表
  --detect_labels.inject_labels.[N]
    optional    array<string>    body    注入检测标签列表
  --detect_labels.lexicon_internal_labels.[N]
    optional    array<string>    body    内置词库检测标签列表
  --detect_labels.lexicon_labels.[N]
    optional    array<string>    body    自定义词库检测标签列表
  --detect_labels.pii_labels.[N]
    optional    array<string>    body    敏感词标签列表
  --detect_labels.supported_language_labels.[N]
    optional    array<string>    body    支持检测语言标签列表
  --detect_opts.[N].enable
    optional    boolean    body    是否启用该检测类型
  --detect_opts.[N].type
    optional    string    body    检测类型，可选：lexicon(词库检测), compliance(合规检测), inject(注入检测), immunity_lexicon(豁免词库),supported_language(语言检测，默认开), pii(敏感词检测), abuse(算力滥用检测)
  --detect_target
    optional    string    body    检测目标，当detect_type=image时生效，ocr代表图片中提取的文本，content代表图片语义
  --not_supported_language_action
    optional    string    body    不支持语言的防护动作，支持pass和block
  --topic_config.black_samples.[N]
    optional    array<string>    body    黑样本列表
  --topic_config.block_response
    optional    string    body    拦截回包内容（仅外层action.category=block时有意义，非block落库归一化为null）
  --topic_config.custom_llm_id
    optional    string    body    关联的自定义大模型ID（可选）
  --topic_config.scope
    optional    string    body    检测作用域，取值 request/response/request_response（值合法性由后端validateTopicConfig校验，契约层不声明enum）
  --topic_config.sensitive_words.[N]
    optional    array<string>    body    敏感词列表
  --topic_config.topic_description
    optional    string    body    话题描述
  --topic_config.topic_name
    optional    string    body    话题名称
  --topic_config.white_samples.[N]
    optional    array<string>    body    白样本列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WAF CreateAiGuardRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateAiGuardRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "abuse_config": {
      "scope": {
        "type": "all_users",
        "user_identifier": "string"
      },
      "threshold": {
        "conditions": [
          {
            "dimension": "input",
            "metric": "call_count",
            "value": 0
          }
        ],
        "time_window_seconds": 0
      }
    },
    "action": {
      "category": "log"
    },
    "custom_answers_id": "string",
    "custom_answers_name": "string",
    "description": "string",
    "detect_labels": {
      "compliance_labels": [
        {}
      ],
      "immunity_lexicon_labels": [
        {}
      ],
      "inject_labels": [
        {}
      ],
      "lexicon_internal_labels": [
        {}
      ],
      "lexicon_labels": [
        {}
      ],
      "pii_labels": [
        {}
      ],
      "supported_language_labels": [
        {}
      ]
    },
    "detect_opts": [
      {
        "enable": true,
        "type": "lexicon"
      }
    ],
    "detect_target": "ocr",
    "name": "string",
    "not_supported_language_action": "pass",
    "topic_config": {
      "black_samples": [
        {}
      ],
      "block_response": "string",
      "custom_llm_id": "string",
      "scope": "string",
      "sensitive_words": [
        {}
      ],
      "topic_description": "string",
      "topic_name": "string",
      "white_samples": [
        {}
      ]
    }
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "detect_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF CreateAiGuardRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则ID
  name
    string    规则名称
  detect_type
    string    检测类别。text: 文本检测, image: 图片检测，为null时代表文字
  detect_target
    string    检测目标，detect_type=image时有效。ocr代表图片中提取的文本，content代表图片语义
  policy_id
    string    策略ID
  status
    string    规则状态，可选：enable(启用), disable(禁用)
  detect_opts.[N].type
    string    检测类型，可选：lexicon(词库检测), compliance(合规检测), inject(注入检测), immunity_lexicon(豁免词库),supported_language(语言检测，默认开), pii(敏感词检测), abuse(算力滥用检测)
  detect_opts.[N].enable
    boolean    是否启用该检测类型
  action.category
    string    动作分类，可选：log(仅记录), block(拦截),desensitize(脱敏)
  detect_labels.compliance_labels.[N]
    array<string>    合规检测标签列表
  detect_labels.inject_labels.[N]
    array<string>    注入检测标签列表
  detect_labels.immunity_lexicon_labels.[N]
    array<string>    豁免词库标签列表
  detect_labels.lexicon_labels.[N]
    array<string>    自定义词库检测标签列表
  detect_labels.lexicon_internal_labels.[N]
    array<string>    内置词库检测标签列表
  detect_labels.supported_language_labels.[N]
    array<string>    支持检测语言标签列表
  detect_labels.pii_labels.[N]
    array<string>    敏感词标签列表
  create_time
    integer    创建时间
  update_time
    integer    更新时间
  detect_labels_info.compliance_labels_info.[N].label
    string    检测标签
  detect_labels_info.compliance_labels_info.[N].name
    string    检测名称
  detect_labels_info.inject_labels_info.[N].label
    string    检测标签
  detect_labels_info.inject_labels_info.[N].name
    string    检测名称
  detect_labels_info.immunity_lexicon_labels_info.[N].label
    string    检测标签
  detect_labels_info.immunity_lexicon_labels_info.[N].name
    string    检测名称
  detect_labels_info.lexicon_labels_info.[N].label
    string    检测标签
  detect_labels_info.lexicon_labels_info.[N].name
    string    检测名称
  detect_labels_info.lexicon_internal_labels_info.[N].label
    string    检测标签
  detect_labels_info.lexicon_internal_labels_info.[N].name
    string    检测名称
  detect_labels_info.supported_language_labels.[N].label
    string    检测标签
  detect_labels_info.supported_language_labels.[N].name
    string    检测名称
  detect_labels_info.pii_labels_info.[N].label
    string    检测标签
  detect_labels_info.pii_labels_info.[N].name
    string    检测名称
  not_supported_language_action
    string    不支持语言的检测防护动作。pass: 放行, block: 拦截
  source
    string    规则来源，system代表系统，custom代表用户创建
  source_id
    string    当source=system时，source_id为默认模板规则的Id
  description
    string    规则描述，最大长度1024
  custom_answers_id
    string    自定义代答库ID（可选，当action.category=block时有效）
  custom_answers_name
    string    自定义代答库名称（可选，当action.category=block时有效，与custom_answers_id对应）
  abuse_config.scope.type
    string    统计范围类型。all_users: 所有用户, single_user: 单个用户
  abuse_config.scope.user_identifier
    string    用户标识字段名，当前支持extra.end_user
  abuse_config.threshold.time_window_seconds
    integer    统计时间窗口（秒），最大86400（1天）
  abuse_config.threshold.conditions.[N].dimension
    string    算力消耗统计维度。input: 仅输入, output: 仅输出, input_output: 输入+输出。call_count仅支持input
  abuse_config.threshold.conditions.[N].metric
    string    阈值指标类型。call_count: 调用次数, char_count: 字符数
  abuse_config.threshold.conditions.[N].value
    integer    阈值数值，必须大于0；call_count最大1000000，char_count最大100000000000000
  topic_config.topic_name
    string    话题名称
  topic_config.topic_description
    string    话题描述
  topic_config.sensitive_words.[N]
    array<string>    敏感词列表
  topic_config.black_samples.[N]
    array<string>    黑样本列表
  topic_config.white_samples.[N]
    array<string>    白样本列表
  topic_config.scope
    string    检测作用域，取值 request/response/request_response（值合法性由后端validateTopicConfig校验，契约层不声明enum）
  topic_config.block_response
    string    拦截回包内容（仅外层action.category=block时有意义，非block落库归一化为null）
  topic_config.custom_llm_id
    string    关联的自定义大模型ID（可选）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": {
    "category": "log"
  },
  "detect_labels": {
    "compliance_labels": [
      "",
      "",
      ""
    ],
    "immunity_lexicon_labels": [
      "111",
      "",
      ""
    ],
    "inject_labels": [
      "",
      "",
      ""
    ],
    "lexicon_labels": [
      "",
      "",
      ""
    ]
  },
  "detect_opts": [
    {
      "enable": true,
      "type": "immunity_lexicon"
    },
    {
      "enable": false,
      "type": "lexicon"
    },
    {
      "enable": false,
      "type": "compliance"
    },
    {
      "enable": false,
      "type": "inject"
    }
  ],
  "id": "b313fef51f874f0e89ec215b80effa9e",
  "name": "llmtt20260209"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
