# ShowVersion

- Description: This API is used to query a specified API version.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /{{version_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --version_id
    required    string    path    API version
```

## Examples

```bash
hcloud KMS ShowVersion --cli-profile=profileName --version_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version
    object    Version object list. For details, see the data structure of the **ApiVersionDetail** field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "v1.0",
  "links": [
    {
      "href": "https://kms.region_id.domain.com/v1.0/",
      "rel": "self"
    }
  ],
  "min_version": "",
  "status": "CURRENT",
  "updated": "2016-10-29T02:00:00Z",
  "version": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
