# ShowEvaluationStateByAssignmentId

This API is used to query the evaluation status of a policy assignment based on the policy assignment ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/policy-states/evaluation-state`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --policy_assignment_id
    required    string    path    Specifies the policy assignment ID.
```

## Examples

```bash
hcloud Config ShowEvaluationStateByAssignmentId --cli-profile=profileName --domain_id=value --policy_assignment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_assignment_id
    string    Specifies the policy assignment ID.
  state
    string    Specifies the evaluation status.
  start_time
    string    Specifies the evaluation start time.
  end_time
    string    Specifies the evaluation end time.
  error_message
    string    Specifies the error message for an evaluation failure.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": "2020-11-19T08:13:27.485Z",
  "error_message": null,
  "policy_assignment_id": "5fb6292765ee7f5e92a7ca4b",
  "start_time": "2020-11-19T08:13:27.441Z",
  "state": "Succeeded"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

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
