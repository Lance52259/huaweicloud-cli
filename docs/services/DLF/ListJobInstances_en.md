# ListJobInstances

Querying Job Instances

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/instances/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLF ListJobInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    -
  instances.[N].jobName
    string    -
  instances.[N].status
    string    -
  instances.[N].planTime
    integer    -
  instances.[N].startTime
    integer    -
  instances.[N].endTime
    integer    -
  instances.[N].executeTime
    integer    -
  instances.[N].instancesId
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
