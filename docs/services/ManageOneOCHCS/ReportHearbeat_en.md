# ReportHearbeat

Receiving Heartbeat Data Reported by TenantPMAgent.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/agent-status`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ReportHearbeat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ReportHearbeat --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ReportHearbeat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
