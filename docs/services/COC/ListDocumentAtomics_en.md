# ListDocumentAtomics

Obtains the atomic capability list.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/atomics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    string    query    -
  --offset
    optional    string    query    -
```

## Examples

```bash
hcloud COC ListDocumentAtomics --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].atomic_unique_key
    string    Unique ID of an atomic capability
  data.[N].atomic_name_zh
    string    Chinese name
  data.[N].atomic_name_en
    string    English name
  data.[N].tags.[N]
    array<string>    Tag information: CLOUD_API and FUNCTION
  total
    integer    Total Number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "atomic_name_en": "string",
      "atomic_name_zh": "string",
      "atomic_unique_key": "string",
      "tags": [
        "string"
      ]
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
