# UpdateTaskRuleset

Modify a task rule set.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `PUT /v2/tasks/{{task_id}}/ruleset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    Task ID
  --[N].if_use
    optional    string    body    Indicates whether the relationship between the task language and rule set is enabled. 1: yes; 0: no.
  --[N].language
    optional    string    body    Rule Set Language
  --[N].rule_set_id
    optional    string    body    Rule Set ID
  --[N].status
    optional    string    body    New/Old data. The default value is 1.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck UpdateTaskRuleset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "if_use": "1",
    "language": "cpp",
    "rule_set_id": "7be4cf0bec9d4bfd8d07077c77329884",
    "status": "1"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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
