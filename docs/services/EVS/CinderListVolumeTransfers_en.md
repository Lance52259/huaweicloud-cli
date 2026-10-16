# CinderListVolumeTransfers

This API is used to query all disk transfers of the current tenant.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/os-volume-transfer`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The maximum number of query results that can be returned. The value must be an integer greater than 0.
  --offset
    optional    integer    query    The query offset. All disk transfers after this offset will be queried. The value must be an integer greater than 0 but less than the number of disk transfers.
```

## Examples

```bash
hcloud EVS CinderListVolumeTransfers --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  transfers.[N].id
    string    Disk transfer ID.
  transfers.[N].links.[N].href
    string    Corresponding shortcut link.
  transfers.[N].links.[N].rel
    string    Shortcut link marker name.
  transfers.[N].name
    string    Name of the disk transfer
  transfers.[N].volume_id
    string    EVS disk ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "transfers": [
    {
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
    },
    {
      "id": "f26c0dee-d20d-4e80-8dee-a8d91b9742a1",
      "links": [
        {
          "href": "https://localhost/v2/firstproject/os-volume-transfer/2",
          "rel": "self"
        },
        {
          "href": "https://localhost/firstproject/os-volume-transfer/2",
          "rel": "bookmark"
        }
      ],
      "name": "second volume transfer",
      "volume_id": "673db275-379f-41af-8371-e1652132b4c1"
    }
  ]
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
