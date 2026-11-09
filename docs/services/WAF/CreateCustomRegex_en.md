# CreateCustomRegex

Add a regex entry to a specified regex set

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/custom-regex-sets/{{regex_set_id}}/regexes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --regex_set_id
    required    string    path    Regex set ID
  --name
    required    string    body    Regex name
  --regex_expression
    required    string    body    Regular expression
```

## Examples

```bash
hcloud WAF CreateCustomRegex --cli-profile=profileName --project_id=value --regex_set_id=value --name=value --regex_expression=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Regex ID
  name
    string    Regex name
  regex_expression
    string    Regular expression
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
  "id": "string",
  "name": "string",
  "regex_expression": "string",
  "update_time": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
