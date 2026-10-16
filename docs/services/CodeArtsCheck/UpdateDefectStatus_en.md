# UpdateDefectStatus

Change the status of detected defects to Resolved or Ignored.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `PUT /v2/tasks/{{task_id}}/defect-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID
  --defect_id
    optional    string    body    Question ID. Use commas (,) to separate multiple question IDs.
  --defect_status
    optional    string    body    Status. The options are as follows: 2: ignored; 1: resolved; 0: not resolved.
```

## Examples

```bash
hcloud CodeArtsCheck UpdateDefectStatus --cli-profile=profileName --task_id=value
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
