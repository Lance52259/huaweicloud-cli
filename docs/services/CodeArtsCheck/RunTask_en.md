# RunTask

Execute the check task.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/tasks/{{task_id}}/run`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck RunTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck RunTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_token": "xLD56Vhd8xxxxxJF3Sd43fT",
    "git_branch": "master",
    "git_url": "http://github.*******.git",
    "username": "test"
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck RunTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
