# ShowTasklog

This interface is used to query task check failure logs. If execute_id is not transferred, the latest check log is queried.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tasks/{{task_id}}/log-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
  --execute_id
    optional    string    query    ID of a single task.
```

## Examples

```bash
hcloud CodeArtsCheck ShowTasklog --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  param_info.url
    string    Repository address
  param_info.branch
    string    Repository Branch
  param_info.language
    string    Repository Language
  param_info.exclude_dir
    string    Excluded Directory
  param_info.encode
    string    Encoding Format
  param_info.compile_config
    string    Compilation Configuration Information
  param_info.rule_template
    string    g Rule set name
  log_info.[N].display_name
    string    Log Title
  log_info.[N].log
    string    Log content
  log_info.[N].level
    string    Log level
  log_info.[N].analysis
    string    Logs
  log_info.[N].faq
    string    Cloud Commerce FAQs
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
