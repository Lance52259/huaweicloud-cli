# ShowProjectQuotas

This API is used to query the instance quotas of a tenant.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/project-quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --type
    optional    string    query    **Definition**:
    Instance type. The value is case-sensitive.
    **Constraints**:
    N/A
    **Range**:
    Enterprise (case-sensitive): distributed instances (in the independent deployment)  Centralization_standard (case-sensitive): centralized instances.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowProjectQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    **Definition**:
    Database engine.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB engine
    **Default Value**:
    N/A
  quotas.resources.[N].used
    integer    **Definition**:
    Shard storage usage (%).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  quotas.resources.[N].quota
    integer    **Definition**:
    Maximum quota of the resource.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 50,
        "type": "instance",
        "used": 4
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
