# CollectResourcesPolicyStatesSummary

This API is used to query resource compliance summary.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/resources/policy-states/summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --resource_id
    optional    string    query    Specifies the resource ID.
  --resource_name
    optional    string    query    Specifies the resource name.
```

## Examples

1. Run `hcloud Config CollectResourcesPolicyStatesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CollectResourcesPolicyStatesSummary --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "resource_id": "value",
    "resource_name": "value"
  }
}
```

```bash
hcloud Config CollectResourcesPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "value": [
    {
      "compliance_state": "NonCompliant",
      "resource": {
        "domain_id": "e74e043fab784a45ad88f5ef6a4bcffc",
        "region_id": "global",
        "resource_id": "011414082b134059b1c5eafe0697cd15",
        "resource_name": "ServiceLinkedAgencyForSecMaster",
        "resource_provider": "iam",
        "resource_type": "agencies"
      },
      "results": {
        "assignment_details": {
          "compliant_count": null,
          "non_compliant_count": 1
        },
        "resource_details": null
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
