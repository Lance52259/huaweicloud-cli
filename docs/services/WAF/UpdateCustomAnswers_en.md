# UpdateCustomAnswers

Update Custom Answer Library

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/aiguard/custom-answers/{{answer_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --answer_id
    required    string    path    **Parameter Description:**
    Answer Library ID
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --answers.[N]
    optional    array<string>    body    Answer list (full replacement)
  --description
    optional    string    body    Answer library description
  --name
    optional    string    body    Answer library name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateCustomAnswers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateCustomAnswers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "answers": [
      {}
    ],
    "description": "string",
    "name": "string"
  },
  "path": {
    "answer_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateCustomAnswers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Answer library ID
  name
    string    Answer library name
  description
    string    Answer library description
  answers.[N]
    array<string>    Answer list (sorted by seq)
  referenced_rules.[N].rule_id
    string    Rule ID
  referenced_rules.[N].rule_name
    string    Policy name
  referenced_rules.[N].policy_id
    string    Policy ID of the rule that references this answer library
  referenced_rules.[N].policy_name
    string    Policy name of the rule that references this answer library
  referenced_rules.[N].detect_opts_type
    string    Rule detection option type, options: lexicon(lexicon detection), compliance(compliance detection), inject(injection detection), immunity_lexicon(exemption lexicon), supported_language(language detection), pii(PII detection), abuse(computing power abuse detection), topic_detect(topic detection), etc.
  create_time
    integer    Creation time
  update_time
    integer    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "answers": [
    "string"
  ],
  "create_time": 0,
  "description": "string",
  "id": "string",
  "name": "string",
  "referenced_rules": [
    {
      "detect_opts_type": "string",
      "policy_id": "string",
      "policy_name": "string",
      "rule_id": "string",
      "rule_name": "string"
    }
  ],
  "update_time": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
