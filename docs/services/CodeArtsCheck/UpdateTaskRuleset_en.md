# UpdateTaskRuleset

Modify a task rule set.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `PUT /v2/tasks/{{task_id}}/ruleset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsCheck UpdateTaskRuleset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "if_use": "value",
    "language": "value",
    "rule_set_id": "value",
    "status": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud CodeArtsCheck UpdateTaskRuleset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
