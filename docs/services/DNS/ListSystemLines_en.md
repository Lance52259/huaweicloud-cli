# ListSystemLines

This API is used to query preset resolution lines.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/system-lines`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    **Definition**
    The number of records returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    0 to 1000
    **Default Value**
    1000
  --locale
    optional    string    query    **Definition**
    The display language.
    **Constraints**
    N/A
    **Range**
    - **zh-cn**: Chinese
    - **en-us**: English
    - **es-us**: Spanish
    - **pt-br**: Portuguese
    **Default Value**
    zh-cn
  --offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
    **Range**
    0 to 2147483647
    **Default Value**
    0
```

## Examples

```bash
hcloud DNS ListSystemLines --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  lines.[N].id
    string    **Definition**
    Line ID
    **Range**
    N/A
  lines.[N].father_id
    string    **Definition**
    Parent line ID.
    **Range**
    N/A
  lines.[N].name
    string    **Definition**
    Line name.
    **Range**
    N/A
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "lines": [
    {
      "father_id": "DEFAULT",
      "id": "default_view",
      "name": "Default"
    },
    {
      "father_id": "REGION",
      "id": "AP",
      "name": "Asia Pacific"
    },
    {
      "father_id": "ISP",
      "id": "Dianxin",
      "name": "China Telecom"
    },
    {
      "father_id": "Dianxin",
      "id": "Dianxin_Huabei",
      "name": "North China"
    },
    {
      "father_id": "Dianxin_Huabei",
      "id": "Dianxin_Beijing",
      "name": "Beijing"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
