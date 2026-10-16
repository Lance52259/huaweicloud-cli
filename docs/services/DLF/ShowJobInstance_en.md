# ShowJobInstance

Querying Job Instance Details

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/{{job_name}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Job instance ID
  --job_name
    required    string    path    Job name
```

## Examples

```bash
hcloud DLF ShowJobInstance --cli-profile=profileName --project_id=value --instance_id=value --job_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    -
  planTime
    integer    -
  startTime
    integer    -
  endTime
    integer    -
  executeTime
    integer    -
  instancesId
    string    -
  total
    integer    -
  nodes.[N].nodeName
    string    -
  nodes.[N].status
    string    -
  nodes.[N].planTime
    integer    -
  nodes.[N].startTime
    integer    -
  nodes.[N].endTime
    integer    -
  nodes.[N].executeTime
    integer    -
  nodes.[N].nodeType
    string    -
  nodes.[N].retryTimes
    integer    -
  nodes.[N].instanceId
    integer    -
  nodes.[N].inputRowCount
    integer    -
  nodes.[N].outputRowCount
    integer    -
  nodes.[N].logPath
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
