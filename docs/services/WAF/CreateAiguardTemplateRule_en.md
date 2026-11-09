# CreateAiguardTemplateRule

Add AI Guard Template Rule

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/{{policy_id}}/llmrules/apply-template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Parameter Description:**
    Language
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    en-us
  --policy_id
    required    string    path    **Parameter Description:**
    Policy ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --template_id
    required    string    body    Template ID (8-character string)
  --action.category
    optional    string    body    Action category, options: log(log only), block(block), desensitize(desensitize)
  --custom_answers_id
    optional    string    body    Custom answer library ID (optional, valid when action.category=block)
  --custom_answers_name
    optional    string    body    Custom answer library name (optional, valid when action.category=block, corresponds to custom_answers_id)
  --name
    optional    string    body    Rule name, optional, generated through template
  --not_supported_language_action
    optional    string    body    Other language detection actions, only effective when added using language template. pass: allow, block: block
  --status
    optional    string    body    Rule status, optional: enable(enabled), disable(disabled)
  --supported_language_labels.[N]
    optional    array<string>    body    Language detection label list, only effective when added using language template
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF CreateAiguardTemplateRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF CreateAiguardTemplateRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "log"
    },
    "custom_answers_id": "string",
    "custom_answers_name": "string",
    "name": "string",
    "not_supported_language_action": "pass",
    "status": "enable",
    "supported_language_labels": [
      {}
    ],
    "template_id": "string"
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF CreateAiguardTemplateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID
  name
    string    Rule name
  detect_type
    string    Detection category. text: text detection, image: image detection, null means text
  detect_target
    string    Detection target, valid when detect_type=image. ocr represents text extracted from image, content represents image semantics
  policy_id
    string    Policy ID
  status
    string    Rule status, options: enable(enabled), disable(disabled)
  detect_opts.[N].type
    string    Detection type, options: lexicon(lexicon detection), compliance(compliance detection), inject(injection detection), immunity_lexicon(exemption lexicon), supported_language(language detection, default on), pii(sensitive word detection), abuse(computing power abuse detection)
  detect_opts.[N].enable
    boolean    Whether to enable this detection type
  action.category
    string    Action category, options: log(log only), block(block), desensitize(desensitize)
  detect_labels.compliance_labels.[N]
    array<string>    Compliance detection label list
  detect_labels.inject_labels.[N]
    array<string>    Injection detection label list
  detect_labels.immunity_lexicon_labels.[N]
    array<string>    Exemption lexicon label list
  detect_labels.lexicon_labels.[N]
    array<string>    Custom lexicon detection label list
  detect_labels.lexicon_internal_labels.[N]
    array<string>    Built-in lexicon detection label list
  detect_labels.supported_language_labels.[N]
    array<string>    Supported detection language label list
  detect_labels.pii_labels.[N]
    array<string>    Sensitive word label list
  create_time
    integer    Creation time
  update_time
    integer    Update time
  detect_labels_info.compliance_labels_info.[N].label
    string    Detection label
  detect_labels_info.compliance_labels_info.[N].name
    string    Detection name
  detect_labels_info.inject_labels_info.[N].label
    string    Detection label
  detect_labels_info.inject_labels_info.[N].name
    string    Detection name
  detect_labels_info.immunity_lexicon_labels_info.[N].label
    string    Detection label
  detect_labels_info.immunity_lexicon_labels_info.[N].name
    string    Detection name
  detect_labels_info.lexicon_labels_info.[N].label
    string    Detection label
  detect_labels_info.lexicon_labels_info.[N].name
    string    Detection name
  detect_labels_info.lexicon_internal_labels_info.[N].label
    string    Detection label
  detect_labels_info.lexicon_internal_labels_info.[N].name
    string    Detection name
  detect_labels_info.supported_language_labels.[N].label
    string    Detection label
  detect_labels_info.supported_language_labels.[N].name
    string    Detection name
  detect_labels_info.pii_labels_info.[N].label
    string    Detection label
  detect_labels_info.pii_labels_info.[N].name
    string    Detection name
  not_supported_language_action
    string    Detection protection action for unsupported languages. pass: allow, block: block
  source
    string    Rule source, system represents system, custom represents user created
  source_id
    string    When source=system, source_id is the ID of the default template rule
  description
    string    Rule description, maximum length 1024
  custom_answers_id
    string    Custom answer library ID (optional, valid when action.category=block)
  custom_answers_name
    string    Custom answer library name (optional, valid when action.category=block, corresponds to custom_answers_id)
  abuse_config.scope.type
    string    Statistics scope type. all_users: all users, single_user: single user
  abuse_config.scope.user_identifier
    string    User identifier field name, currently supports extra.end_user
  abuse_config.threshold.time_window_seconds
    integer    Statistics time window (seconds), maximum 86400 (1 day)
  abuse_config.threshold.conditions.[N].dimension
    string    Computing power consumption statistics dimension. input: input only, output: output only, input_output: input+output. call_count only supports input
  abuse_config.threshold.conditions.[N].metric
    string    Threshold metric type. call_count: call count, char_count: character count
  abuse_config.threshold.conditions.[N].value
    integer    Threshold value, must be greater than 0; call_count maximum 1000000, char_count maximum 100000000000000
  topic_config.topic_name
    string    Topic name
  topic_config.topic_description
    string    Topic description
  topic_config.sensitive_words.[N]
    array<string>    Sensitive word list
  topic_config.black_samples.[N]
    array<string>    Black sample list
  topic_config.white_samples.[N]
    array<string>    White sample list
  topic_config.scope
    string    Detection scope, values: request/response/request_response (value validity is validated by backend validateTopicConfig, contract layer does not declare enum)
  topic_config.block_response
    string    Block response content (only meaningful when outer action.category=block, normalized to null when not block)
  topic_config.custom_llm_id
    string    Associated custom LLM ID (optional)
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
