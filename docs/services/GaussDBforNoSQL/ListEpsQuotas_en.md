# ListEpsQuotas

This API is used to query enterprise project quotas.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-projects/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_name
    optional    string    query    **Definition**
    Enterprise project name. Fuzzy search is supported. If this parameter is not specified, all enterprise project quotas are returned.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried.
    **Constraints**
    N/A
    **Range**
    The value ranges from 1 to 100.
    **Default Value**
    If this parameter is not transferred, the first 100 records are queried by default.
  --offset
    optional    integer    query    **Definition**
    Index offset.
    **Constraints**
    The value must be a positive integer,the query starts from the next piece of data indexed by this parameter.
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

```bash
hcloud GaussDBforNoSQL ListEpsQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": [
    {
      "enterprise_project_id": "c0348bb1-d09d-4ee2-8edd-53e496fe6b52",
      "enterprise_project_name": "test1",
      "quota": {
        "instance": 500,
        "ram": 2000,
        "vcpus": 1000
      },
      "used": {
        "instance": 15,
        "ram": 256,
        "vcpus": 88
      }
    },
    {
      "enterprise_project_id": "780a6b1f-58b8-4df6-a85e-326d052de704",
      "enterprise_project_name": "test2",
      "quota": {
        "instance": 500,
        "ram": 2000,
        "vcpus": 1000
      },
      "used": {
        "instance": 36,
        "ram": 192,
        "vcpus": 64
      }
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
