# ListProjectTags

This API is used to query tag information.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v2/{{project_id}}/cfw-cfw/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

```bash
hcloud CFW ListProjectTags --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    **Definition**
    Tag key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N].value.[N]
    array<string>    Tag value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "test",
      "value": [
        "1"
      ]
    },
    {
      "key": "tag_zjw-1",
      "value": [
        "1"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
