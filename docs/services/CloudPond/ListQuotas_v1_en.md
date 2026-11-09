# ListQuotas

This API is used to query resource quotas.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:quota:list](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/quotas`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
```

## Examples

```bash
hcloud CloudPond ListQuotas/v1 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].type
    string    Resource type
    - **edge_site**:[ edge site](tag: hws)
    - **compute_device**: compute device
  quotas.resources.[N].quota
    integer    Total resource quota.
    The default quota is **10**, which can be changed.
  quotas.resources.[N].used
    integer    Number of registered edge sites.
    The value ranges from **0** to the value of **quota**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 10,
        "type": "edge_site",
        "used": 7
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
