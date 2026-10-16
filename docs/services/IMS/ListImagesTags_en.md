# ListImagesTags

This API is used to query all the image tags.

- Service: IMS (IMS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/images/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud IMS ListImagesTags --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Specifies the tag key. The tag key contains a maximum of 127 Unicode characters and cannot be left blank.
  tags.[N].values.[N]
    array<string>    Lists the tag values. Each value can contain a maximum of 255 Unicode characters. If this parameter is left blank, any value is matched. If multiple values are listed, images that have any of the values will be returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key9",
      "values": [
        "value9"
      ]
    },
    {
      "key": "key8",
      "values": [
        ""
      ]
    },
    {
      "key": "key3",
      "values": [
        "valueXX",
        "value3"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
