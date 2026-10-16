# ListTaskRuleset

List of selected rule sets of a query task.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/{{task_id}}/rulesets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud CodeArtsCheck ListTaskRuleset --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].template_id
    string    Rule Set ID
  [N].language
    string    Rule Set Language
  [N].template_name
    string    Rule Set
  [N].type
    string    Rule set status. The options are as follows: optional; selected.
  [N].status
    string    Rule set attribute. The value 0 indicates the default user rule set, and the value 1 indicates the default system rule set.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "language": "Java",
    "status": "0",
    "template_id": "396e1c2511744f6fa199d33b26038edd",
    "template_name": "Java_cmetrics",
    "type": "selected"
  },
  {
    "language": "html",
    "status": "1",
    "template_id": "4e988c481b4c46d0a3297fbe343a662d",
    "template_name": "General Check Rule Set",
    "type": "optional"
  }
]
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
