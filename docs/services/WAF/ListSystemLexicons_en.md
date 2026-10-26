# ListSystemLexicons

Query System Lexicon List

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/system-lexicons`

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
  --type
    optional    string    query    **Parameter Description:**
    Lexicon type
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
```

## Examples

```bash
hcloud WAF ListSystemLexicons --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  items.[N].label
    string    Lexicon code
  items.[N].name
    string    Lexicon name
  items.[N].type
    string    Lexicon type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "label": "GoalHijacking",
      "name": "Goal Hijacking",
      "type": "inject"
    },
    {
      "label": "RolePlayInstruction",
      "name": "Role Play Instruction",
      "type": "inject"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
