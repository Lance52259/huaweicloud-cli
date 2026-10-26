# ListJobInstances

Querying Job Instances

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/instances/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLF ListJobInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
