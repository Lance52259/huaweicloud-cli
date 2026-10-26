# CheckRulesetParameters

Querying the Check Parameters of a Task Rule Set

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v3/{{project_id}}/tasks/{{task_id}}/ruleset/{{ruleset_id}}/check-parameters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ruleset_id
    required    string    path    Rule Set ID
  --task_id
    required    string    path    Task ID
  --language
    required    string    query    Rule Set Language
  --limit
    optional    integer    query    Number of records displayed on each page. This parameter is optional.
  --offset
    optional    integer    query    Pagination index, offset, which is optional.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck CheckRulesetParameters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck CheckRulesetParameters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "ruleset_id": "value",
    "task_id": "value"
  },
  "query": {
    "language": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck CheckRulesetParameters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].check_id
    integer    Check Tool ID
  data.[N].name
    string    Compilation Parameter Name
  data.[N].checker_configs.[N].name
    string    Check the parameter name.
  data.[N].checker_configs.[N].cfg_key
    string    Check the key value corresponding to the parameter.
  data.[N].checker_configs.[N].default_value
    string    Checking the Default Value of a Parameter
  data.[N].checker_configs.[N].option_value
    string    Check the optional parameters.
  data.[N].checker_configs.[N].is_required
    integer    0: optional; 1: mandatory
  data.[N].checker_configs.[N].description
    string    Check Parameter Description
  data.[N].checker_configs.[N].type
    integer    Parameter type. The options are as follows: 0: text; 2: optional.
  data.[N].checker_configs.[N].status
    string    Parameter status. The options are on (enabled) and off (disabled).
  data.[N].checker_configs.[N].value
    string    The value of check parameter
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
