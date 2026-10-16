# ShowBaremetalServerVolumeInfo

Querying EVS Disks Attached to a BMS

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/baremetalservers/{{server_id}}/os-volume_attachments`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID. You can obtain the BMS ID from the BMS console or using the Querying BMSs (Native OpenStack API) API.
```

## Examples

```bash
hcloud BMS ShowBaremetalServerVolumeInfo --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volumeAttachments.[N].id
    string    Specifies the ID of the attached resource.
  volumeAttachments.[N].serverId
    string    Specifies the ID of the BMS to which the disk is attached.
  volumeAttachments.[N].volumeId
    string    Specifies the ID of the disk attached to the BMS.
  volumeAttachments.[N].device
    string    Specifies the mount directory, for example, dev/sdd.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volumeAttachments": [
    {
      "device": "/dev/sdd",
      "id": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803"
    },
    {
      "device": "/dev/sdc",
      "id": "a26887c6-c47b-4654-abb5-dfadf7d3f804",
      "serverId": "4d8c3732-a248-40ed-bebc-539a6ffd25c0",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f804"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
