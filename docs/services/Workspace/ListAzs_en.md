# ListAzs

Queries AZs where Huawei Cloud Workspace is available.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/availability-zones/summary`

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
hcloud Workspace ListAzs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  support_type.[N]
    array<string>    Supported type.
  default_type
    string    Default type.
  azs.{*}.[N].availability_zone
    string    AZ name.
  azs.{*}.[N].i18n.zh_cn
    string    AZ name in Chinese.
  azs.{*}.[N].i18n.en_us
    string    AZ name in English.
  azs.{*}.[N].i18n.es_us
    string    AZ name in Spanish.
  azs.{*}.[N].i18n.pt_br
    string    AZ name in Portuguese.
  azs.{*}.[N].default_availability_zone
    boolean    Whether the AZ is the default one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "azs": {
    "CENTER": [
      {
        "availability_zone": "string",
        "default_availability_zone": true,
        "i18n": {
          "en_us": "string",
          "zh_cn": "string"
        }
      }
    ],
    "IES": [
      {
        "availability_zone": "string",
        "default_availability_zone": true,
        "i18n": {
          "en_us": "string",
          "zh_cn": "string"
        }
      }
    ]
  },
  "default_type": "string",
  "support_type": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
