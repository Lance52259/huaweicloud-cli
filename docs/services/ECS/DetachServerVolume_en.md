# DetachServerVolume

This API is used to detach an EVS disk from an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/cloudservers/{{server_id}}/detachvolume/{{volume_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --volume_id
    required    string    path    Specifies the disk ID.
  --delete_flag
    optional    string    query    Indicates whether to forcibly detach a data disk.
    
    - If yes, set it to 1.
    - If no, set it to 0.
    It is set to 0 by default.
```

## Examples

```bash
hcloud ECS DetachServerVolume --cli-profile=profileName --project_id=value --server_id=value --volume_id=value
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
