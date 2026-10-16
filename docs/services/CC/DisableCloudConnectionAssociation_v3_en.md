# DisableCloudConnectionAssociation

This API is used to disable a cloud connection association.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/disable-association`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cloud_connection_id
    required    string    path    Cloud connection ID.
  --domain_id
    required    string    path    Account ID.
  --association.attachment_id
    required    string    body    Attachment ID of the cloud connection.
  --association.segment_id
    required    string    body    Cloud connection segment ID.
```

## Examples

1. Run `hcloud CC DisableCloudConnectionAssociation/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC DisableCloudConnectionAssociation/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "association": {
      "attachment_id": "value",
      "segment_id": "value"
    }
  },
  "path": {
    "cloud_connection_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC DisableCloudConnectionAssociation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "association": {
    "attachment_id": "8beadcb2-9d39-4a69-adeb-be7b42a88f9f",
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "created_at": "2024-06-05T07:08:09.479Z",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "segment_id": "fec6b8c2-e4f7-4aa0-99f2-3f21061ee533",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
