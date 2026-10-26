# ListAiGuardRule

Query AI Guard Rule List by Policy ID

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/{{policy_id}}/llmrules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Parameter Description:**
    Policy ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --detect_opt
    optional    string    query    **Parameter Description:**
    Detection option type
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --detect_type
    optional    string    query    **Parameter Description:**
    Detection type
    **Constraints:**
    N/A
    **Value Range:**
    text(text detection), image(image detection)
    **Default Value:**
    N/A
  --limit
    optional    integer    query    **Parameter Description:**
    Maximum count
    **Constraints:**
    N/A
    **Value Range:**
    1-1000
    **Default Value:**
    10
  --name
    optional    string    query    **Parameter Description:**
    Rule name
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --offset
    optional    integer    query    **Parameter Description:**
    Offset
    **Constraints:**
    N/A
    **Value Range:**
    0-10000
    **Default Value:**
    0
  --status
    optional    string    query    **Parameter Description:**
    Rule status
    **Constraints:**
    N/A
    **Value Range:**
    enable, disable
    **Default Value:**
    N/A
  --with_template
    optional    boolean    query    **Parameter Description:**
    Whether to query template rules
    **Constraints:**
    N/A
    **Value Range:**
    true, false
    **Default Value:**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListAiGuardRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListAiGuardRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "detect_opt": "value",
    "detect_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "with_template": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListAiGuardRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  items.[N].id
    string    Rule ID
  items.[N].name
    string    Rule name
  items.[N].detect_type
    string    Detection category. text: text detection, image: image detection, null means text
  items.[N].detect_target
    string    Detection target, valid when detect_type=image. ocr represents text extracted from image, content represents image semantics
  items.[N].policy_id
    string    Policy ID
  items.[N].status
    string    Rule status, options: enable(enabled), disable(disabled)
  items.[N].detect_opts.[N].type
    string    Detection type, options: lexicon(lexicon detection), compliance(compliance detection), inject(injection detection), immunity_lexicon(exemption lexicon), supported_language(language detection, default on), pii(sensitive word detection), abuse(computing power abuse detection)
  items.[N].detect_opts.[N].enable
    boolean    Whether to enable this detection type
  items.[N].action.category
    string    Action category, options: log(log only), block(block), desensitize(desensitize)
  items.[N].detect_labels.compliance_labels.[N]
    array<string>    Compliance detection label list
  items.[N].detect_labels.inject_labels.[N]
    array<string>    Injection detection label list
  items.[N].detect_labels.immunity_lexicon_labels.[N]
    array<string>    Exemption lexicon label list
  items.[N].detect_labels.lexicon_labels.[N]
    array<string>    Custom lexicon detection label list
  items.[N].detect_labels.lexicon_internal_labels.[N]
    array<string>    Built-in lexicon detection label list
  items.[N].detect_labels.supported_language_labels.[N]
    array<string>    Supported detection language label list
  items.[N].detect_labels.pii_labels.[N]
    array<string>    Sensitive word label list
  items.[N].create_time
    integer    Creation time
  items.[N].update_time
    integer    Update time
  items.[N].detect_labels_info.compliance_labels_info.[N].label
    string    Detection label
  items.[N].detect_labels_info.compliance_labels_info.[N].name
    string    Detection name
  items.[N].detect_labels_info.inject_labels_info.[N].label
    string    Detection label
  items.[N].detect_labels_info.inject_labels_info.[N].name
    string    Detection name
  items.[N].detect_labels_info.immunity_lexicon_labels_info.[N].label
    string    Detection label
  items.[N].detect_labels_info.immunity_lexicon_labels_info.[N].name
    string    Detection name
  items.[N].detect_labels_info.lexicon_labels_info.[N].label
    string    Detection label
  items.[N].detect_labels_info.lexicon_labels_info.[N].name
    string    Detection name
  items.[N].detect_labels_info.lexicon_internal_labels_info.[N].label
    string    Detection label
  items.[N].detect_labels_info.lexicon_internal_labels_info.[N].name
    string    Detection name
  items.[N].detect_labels_info.supported_language_labels.[N].label
    string    Detection label
  items.[N].detect_labels_info.supported_language_labels.[N].name
    string    Detection name
  items.[N].detect_labels_info.pii_labels_info.[N].label
    string    Detection label
  items.[N].detect_labels_info.pii_labels_info.[N].name
    string    Detection name
  items.[N].not_supported_language_action
    string    Detection protection action for unsupported languages. pass: allow, block: block
  items.[N].source
    string    Rule source, system represents system, custom represents user created
  items.[N].source_id
    string    When source=system, source_id is the ID of the default template rule
  items.[N].description
    string    Rule description, maximum length 1024
  items.[N].custom_answers_id
    string    Custom answer library ID (optional, valid when action.category=block)
  items.[N].custom_answers_name
    string    Custom answer library name (optional, valid when action.category=block, corresponds to custom_answers_id)
  items.[N].abuse_config.scope.type
    string    Statistics scope type. all_users: all users, single_user: single user
  items.[N].abuse_config.scope.user_identifier
    string    User identifier field name, currently supports extra.end_user
  items.[N].abuse_config.threshold.time_window_seconds
    integer    Statistics time window (seconds), maximum 86400 (1 day)
  items.[N].abuse_config.threshold.conditions.[N].dimension
    string    Computing power consumption statistics dimension. input: input only, output: output only, input_output: input+output. call_count only supports input
  items.[N].abuse_config.threshold.conditions.[N].metric
    string    Threshold metric type. call_count: call count, char_count: character count
  items.[N].abuse_config.threshold.conditions.[N].value
    integer    Threshold value, must be greater than 0; call_count maximum 1000000, char_count maximum 100000000000000
  items.[N].topic_config.topic_name
    string    Topic name
  items.[N].topic_config.topic_description
    string    Topic description
  items.[N].topic_config.sensitive_words.[N]
    array<string>    Sensitive word list
  items.[N].topic_config.black_samples.[N]
    array<string>    Black sample list
  items.[N].topic_config.white_samples.[N]
    array<string>    White sample list
  items.[N].topic_config.scope
    string    Detection scope, values: request/response/request_response (value validity is validated by backend validateTopicConfig, contract layer does not declare enum)
  items.[N].topic_config.block_response
    string    Block response content (only meaningful when outer action.category=block, normalized to null when not block)
  items.[N].topic_config.custom_llm_id
    string    Associated custom LLM ID (optional)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
        "inject_labels": [
          "",
          "",
          ""
        ],
        "lexicon_labels": [
          "11",
          "",
          ""
        ]
      },
      "detect_opts": [
        {
          "enable": true,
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
      "name": "llmtt202602091",
      "status": "disable"
    }
  ],
  "total": 2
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
