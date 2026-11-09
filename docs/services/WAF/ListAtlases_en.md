# ListAtlases

Query the list of image libraries

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/atlases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of items per page, 1~100, default is 10
  --name
    optional    string    query    Image library name (fuzzy match)
  --offset
    optional    integer    query    Pagination offset, default is 0
  --type
    optional    integer    query    Image library type 0=allowlist / 1=denylist
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListAtlases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListAtlases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListAtlases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  items.[N].id
    string    Image library ID
  items.[N].name
    string    Image library name
  items.[N].type
    integer    Image library type: 0 for allowlist (exemption/trusted samples), 1 for denylist (sensitive/blocked samples)
  items.[N].description
    string    Image library description
  items.[N].create_time
    integer    Creation time in milliseconds
  items.[N].update_time
    integer    Update time in milliseconds
  items.[N].image_count
    integer    Number of images in the library that have been added (status >= 0) and not deleted; returns 0 upon creation
  items.[N].referenced_rules.[N].rule_id
    string    Rule ID
  items.[N].referenced_rules.[N].rule_name
    string    Policy name
  items.[N].referenced_rules.[N].policy_id
    string    Policy ID of the rule that references this answer library
  items.[N].referenced_rules.[N].policy_name
    string    Policy name of the rule that references this answer library
  items.[N].referenced_rules.[N].detect_opts_type
    string    Rule detection option type, options: lexicon(lexicon detection), compliance(compliance detection), inject(injection detection), immunity_lexicon(exemption lexicon), supported_language(language detection), pii(PII detection), abuse(computing power abuse detection), topic_detect(topic detection), etc.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "total": 0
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
