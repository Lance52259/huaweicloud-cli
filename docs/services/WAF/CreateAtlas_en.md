# CreateAtlas

Create an image library (0=allowlist/exemption/trusted samples, 1=denylist/sensitive/blocked samples)

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/atlases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Image library name, unique within the same project
  --type
    required    integer    body    Image library type: 0 for allowlist (exemption/trusted samples), 1 for denylist (sensitive/blocked samples)
  --description
    optional    string    body    Image library description
```

## Examples

```bash
hcloud WAF CreateAtlas --cli-profile=profileName --project_id=value --name=value --type=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Image library ID
  name
    string    Image library name
  type
    integer    Image library type: 0 for allowlist (exemption/trusted samples), 1 for denylist (sensitive/blocked samples)
  description
    string    Image library description
  create_time
    integer    Creation time in milliseconds
  update_time
    integer    Update time in milliseconds
  image_count
    integer    Number of images in the library that have been added (status >= 0) and not deleted; returns 0 upon creation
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "description": "string",
  "id": "string",
  "image_count": 0,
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
  "type": 0,
  "update_time": 0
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
