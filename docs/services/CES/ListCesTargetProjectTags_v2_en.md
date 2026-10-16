# ListCesTargetProjectTags

This API is used to query tags of a type of resources in a Cloud Eye project.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{resource_type}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
    The value can only be **CES-alarm** (alarm rules). It contains 1 to 32 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CES ListCesTargetProjectTags/v2 --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    **Definition**
    Tag name.
    **Range**
    Each tag key can contain a maximum of 128 Unicode characters.
  tags.[N].values.[N]
    array<string>    **Definition**
    Tag value.
    **Range**
    It can contain a maximum of 255 Unicode characters. If **values** is not specified, any parameter value can be queried.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value1",
        "value2"
      ]
    }
  ]
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
