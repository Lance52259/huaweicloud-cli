# BatchStopServers

This API is used to stop ECSs in a batch based on the specified ECS ID list. A maximum of 1000 ECSs can be stopped at a time.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST 02 /v1/{{project_id}}/cloudservers/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --os-stop.servers.[N].id
    required    string    body    ECS Instance ID
  --os-stop.type
    optional    string    body    Specifies an ECS stop type. The default value is SOFT.
    
    - SOFT：normal ECS stop (default)
    - HARD：forcible ECS stop
```

## Examples

```bash
hcloud ECS BatchStopServers --cli-profile=profileName --project_id=value --os-stop.servers.[N].id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the ID of an asynchronous request task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
