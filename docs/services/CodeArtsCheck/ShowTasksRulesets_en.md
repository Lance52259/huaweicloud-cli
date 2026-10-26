# ShowTasksRulesets

List of selected rule sets of a query task.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v3/{{project_id}}/tasks/{{task_id}}/rulesets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 1000 records can be displayed on each page.
  --offset
    optional    integer    query    Pagination index, offset
```

## Examples

```bash
hcloud CodeArtsCheck ShowTasksRulesets --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  info.[N].template_id
    string    Rule Set ID
  info.[N].language
    string    Rule Set Language
  info.[N].template_name
    string    Rule Set
  info.[N].type
    string    Rule set status. The options are as follows: optional; selected.
  info.[N].status
    string    Rule set attribute. The value 0 indicates the default user rule set, and the value 1 indicates the default system rule set.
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
