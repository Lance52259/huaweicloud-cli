# ReportHearbeat

Receiving Heartbeat Data Reported by TenantPMAgent.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/agent-status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    string    body    Indicates the nativeId of the resource.
  --meta_data.os_arch
    optional    string    body    Indicates the OS type.
  --meta_data.os_name
    optional    string    body    Indicates the OS name.
  --meta_data.version
    optional    string    body    Indicates the Agent version number.
  --namespace
    optional    string    body    Indicates the type of the resource (SYS.ECS, SYS.SERVER).
  --status
    optional    string    body    Indicates the Agent status.
  --time
    optional    integer    body    Indicates the time stamp of the Agent.
```

## Examples

1. Run `hcloud ManageOneOCHCS ReportHearbeat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ReportHearbeat --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_id": "value",
    "meta_data": {
      "os_arch": "value",
      "os_name": "value",
      "version": "value"
    },
    "namespace": "value",
    "status": "value",
    "time": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ReportHearbeat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "download_url": "http://ip:port/bucketName/file.name.tar.gz",
  "md5": "1a79a4d60de6718e8e5b326e338ae533",
  "version": "6.5.0"
}
```

## Common Error Codes

No built-in error code data for this service.
