# AttachServerVolume

This API is used to attach a disk to an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/{{server_id}}/attachvolume`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --volumeAttachment.volumeId
    required    string    body    Specifies the ID of the disk to be attached. The value is in UUID format.
  --dry_run
    optional    boolean    body    Specifies whether to check the request and reset ECS passwords.
    
    - true: indicates that only the password reset request is sent and the passwords for logging in to the ECSs will not be reset. Check items include mandatory parameters, request format, and service restrictions. If the check fails, the system returns an error. If the check result is as expected, the system properly responds.
    - false: indicates that only the password reset request is sent and the passwords for logging in to the ECSs will be reset if the check result is as expected.
    
    The default value is false.
  --volumeAttachment.count
    optional    integer    body    Specifies the number of disks.
    
    If volumeId is unavailable and dry_run is set to true, count is available. If count is unavailable, the number of disks is 1 by default.
  --volumeAttachment.device
    optional    string    body    Indicates the disk device name.
    
    > NOTE:
    
    - The new disk device name cannot be the same as an existing one.
    
    - This parameter is mandatory for Xen ECSs. Set the parameter value to /dev/sda for the system disks of such ECSs and to /dev/sdx for data disks, where x is a letter in alphabetical order. For example, if there are two data disks, set the device names of the two data disks to /dev/sdb and /dev/sdc, respectively. If you set a device name starting with /dev/vd, the system uses /dev/sd by default.
    
    - For KVM ECSs, set the parameter value to /dev/vda for system disks. The device names for data disks of KVM ECSs are optional. If the device names of data disks are required, set them in alphabetical order. For example, if there are two data disks, set the device names of the two data disks to /dev/vdb and /dev/vdc, respectively. If you set a device name starting with /dev/sd, the system uses /dev/vd by default.
  --volumeAttachment.hw:passthrough
    optional    string    body    - true: the disk device type is SCSI, which allows ECS OSs to directly access the underlying storage media. SCSI reservation commands are supported.
    - false: the disk device type is VBD, which supports only simple SCSI read/write commands.
    If volumeId is unavailable and dry_run is set to true, hw:passthrough is available and must be specified.
  --volumeAttachment.volume_type
    optional    string    body    Specifies the disk type.
    
    If volumeId is unavailable and dry_run is set to true, volume_type is available and must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS AttachServerVolume --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS AttachServerVolume --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": false,
    "volumeAttachment": {
      "count": 0,
      "device": "/dev/sda",
      "hw:passthrough": "string",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
      "volume_type": "string"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS AttachServerVolume --cli-profile=profileName --cli-jsonInput=request.json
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
