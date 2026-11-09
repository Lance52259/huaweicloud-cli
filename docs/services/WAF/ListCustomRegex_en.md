# ListCustomRegex

Query the list of regex entries under a regex set

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/custom-regex-sets/{{regex_set_id}}/regexes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --regex_set_id
    required    string    path    Regex set ID
  --limit
    optional    integer    query    -
  --name
    optional    string    query    Regex name (fuzzy match)
  --offset
    optional    integer    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListCustomRegex --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListCustomRegex --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "regex_set_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListCustomRegex --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  items.[N].id
    string    Regex ID
  items.[N].name
    string    Regex name
  items.[N].regex_expression
    string    Regular expression
  items.[N].create_time
    integer    Creation time (millisecond timestamp)
  items.[N].update_time
    integer    Update time (millisecond timestamp)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "create_time": 0,
      "id": "string",
      "name": "string",
      "regex_expression": "string",
      "update_time": 0
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
