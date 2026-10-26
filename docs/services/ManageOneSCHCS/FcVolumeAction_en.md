# FcVolumeAction

Attach an EVS disk to the cloud host or detach an EVS disk from the cloud host.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcevs/volumes/{{volume_id}}/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --volume_id
    required    string    path    Indicates the ID of an EVS disk.
  --action
    required    string    body    Indicates the operation type. The value can be attach, detach.
  --cloud_infra_id
    required    string    body    Indicates a Cloud Resource Pool ID.
  --vm_id.[N]
    required    array<string>    body    Indicates the ID of a cloud host.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS FcVolumeAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS FcVolumeAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "cloud_infra_id": "value",
    "vm_id": [
      {}
    ]
  },
  "path": {
    "volume_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS FcVolumeAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "1111111111111"
}
```

## Common Error Codes

No built-in error code data for this service.
