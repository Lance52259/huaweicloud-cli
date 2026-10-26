# StopJob

This API is used to stop a job.

- Service: CDM (CDM)
- API Version: v1
- Request: `PUT /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/job/{{job_name}}/stop`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --job_name
    required    string    path    Job name
```

## Examples

```bash
hcloud CDM StopJob --cli-profile=profileName --project_id=value --cluster_id=value --job_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  validation-result.[N].message
    string    Error message
  validation-result.[N].status
    string    ERROR,WARNING
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
