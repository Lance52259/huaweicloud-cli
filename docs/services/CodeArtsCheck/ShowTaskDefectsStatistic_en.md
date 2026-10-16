# ShowTaskDefectsStatistic

This interface is used to query defect details based on the check task ID.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/tasks/{{task_id}}/defects-statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID
```

## Examples

```bash
hcloud CodeArtsCheck ShowTaskDefectsStatistic --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  severity.critical
    integer    Critical
  severity.major
    integer    Major
  severity.minor
    integer    Minor
  severity.suggestion
    integer    Suggestion
  status.unresolved
    integer    Unsolved
  status.resolved
    integer    Solved
  status.dismissed
    integer    Ignored
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "severity": {
    "critical": 120,
    "major": 877,
    "minor": 79,
    "suggestion": 3
  },
  "status": {
    "dismissed": 5,
    "resolved": 79,
    "unresolved": 877
  }
}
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
