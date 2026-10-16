# RunTask

Execute the check task.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/tasks/{{task_id}}/run`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID
  --access_token
    optional    string    body    Token of the user who has the permission on the temporary repository corresponding to the task.
  --git_branch
    optional    string    body    Temporary warehouse branch corresponding to the task.
  --git_url
    optional    string    body    Temporary repository address corresponding to the task.
  --username
    optional    string    body    Name of the user who has the permission on the temporary repository corresponding to the task.
```

## Examples

1. Run `hcloud CodeArtsCheck RunTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck RunTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_token": "value",
    "git_branch": "value",
    "git_url": "value",
    "username": "value"
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud CodeArtsCheck RunTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  exec_id
    string    Execution ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "exec_id": "d163535d0*******81d6a7654443e"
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
