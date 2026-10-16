# CinderCreateVolumeTransfer

This API is used to create a disk transfer. After the transfer has been created, a transfer ID and an authentication key are returned.

- Service: EVS (EVS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/os-volume-transfer`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --transfer.name
    required    string    body    Name of the disk transfer. The value can contain a maximum of 255 bytes.
  --transfer.volume_id
    required    string    body    EVS disk ID.
    
                You can obtain the value from [Querying Details About All Disks] (https://support.huaweicloud.com/en-us/api-evs/evs_04_3033.html).
```

## Examples

```bash
hcloud EVS CinderCreateVolumeTransfer --cli-profile=profileName --project_id=value --transfer.name=value --transfer.volume_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  transfer.auth_key
    string    Authentication key of the disk transfer.
  transfer.created_at
    string    Time when the disk transfer was created.
    
                Time format: UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  transfer.id
    string    Disk transfer ID.
  transfer.links.[N].href
    string    Corresponding shortcut link.
  transfer.links.[N].rel
    string    Shortcut link marker name.
  transfer.name
    string    Name of the disk transfer.
  transfer.volume_id
    string    EVS disk ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "transfer": {
    "auth_key": "9266c59563c84664",
    "created_at": "2015-02-25T03:56:53.081642",
    "id": "1a7059f5-8ed7-45b7-8d05-2811e5d09f24",
    "links": [
      {
        "href": "https://localhost/v2/firstproject/os-volume-transfer/3",
        "rel": "self"
      },
      {
        "href": "https://localhost/firstproject/os-volume-transfer/3",
        "rel": "bookmark"
      }
    ],
    "name": "first volume",
    "volume_id": "c86b9af4-151d-4ead-b62c-5fb967af0e37"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
