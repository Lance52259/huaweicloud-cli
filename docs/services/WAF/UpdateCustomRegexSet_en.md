# UpdateCustomRegexSet

Update a custom regex set

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/aiguard/custom-regex-sets/{{regex_set_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --regex_set_id
    required    string    path    Regex set ID
  --description
    optional    string    body    Regex set description
  --name
    optional    string    body    Regex set name
```

## Examples

```bash
hcloud WAF UpdateCustomRegexSet --cli-profile=profileName --project_id=value --regex_set_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Regex set ID
  name
    string    Regex set name
  description
    string    Regex set description
  regex_count
    integer    Number of regex entries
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
    integer    Creation time (millisecond timestamp)
  update_time
    integer    Update time (millisecond timestamp)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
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
  "regex_count": 0,
  "update_time": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
