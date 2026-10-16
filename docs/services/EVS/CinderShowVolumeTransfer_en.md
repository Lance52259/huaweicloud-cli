# CinderShowVolumeTransfer

This API is used to query the details of a disk transfer, including the transfer creation time, transfer ID, and transfer name.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/os-volume-transfer/{{transfer_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --transfer_id
    required    string    path    The transfer ID.
```

## Examples

```bash
hcloud EVS CinderShowVolumeTransfer --cli-profile=profileName --project_id=value --transfer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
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

### Successful response example (HTTP 200)

```json
{
  "transfer": {
    "created_at": "2015-02-25T03:56:53.081642",
    "id": "cac5c677-73a9-4288-bb9c-b2ebfb547377",
    "links": [
      {
        "href": "https://localhost/v2/firstproject/os-volume-transfer/1",
        "rel": "self"
      },
      {
        "href": "https://localhost/firstproject/os-volume-transfer/1",
        "rel": "bookmark"
      }
    ],
    "name": "first volume transfer",
    "volume_id": "894623a6-e901-4312-aa06-4275e6321cce"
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
