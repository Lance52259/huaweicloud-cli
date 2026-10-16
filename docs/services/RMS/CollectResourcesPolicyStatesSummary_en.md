# CollectResourcesPolicyStatesSummary

This API is used to query the compliance summary results by resource ID.

- Service: RMS (RMS)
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

1. Run `hcloud RMS CollectResourcesPolicyStatesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS CollectResourcesPolicyStatesSummary --skeleton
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
hcloud RMS CollectResourcesPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
  value
    array    Specifies the resource compliance summary.
  value.compliance_state
    string    Specifies the resource compliance status.
  value.resource
    string    -
  value.resource.domain_id
    string    Specifies the ID of the user that the resource belongs to.
  value.resource.region_id
    string    Specifies the region ID.
  value.resource.resource_id
    string    Specifies the resource ID.
  value.resource.resource_name
    string    Specifies the resource name.
  value.resource.resource_provider
    string    Specifies the provider name.
  value.resource.resource_type
    string    Specifies the resource type.
  value.results
    string    -
  value.results.assignment_details
    string    -
  value.results.assignment_details.compliant_count
    integer    Specifies the number of compliant resources.
  value.results.assignment_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  value.results.resource_details
    string    -
  value.results.resource_details.compliant_count
    integer    Specifies the number of compliant resources.
  value.results.resource_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "value": [
    {
      "compliance_state": "string",
      "resource": {
        "domain_id": "string",
        "region_id": "string",
        "resource_id": "string",
        "resource_name": "string",
        "resource_provider": "string",
        "resource_type": "string"
      },
      "results": {
        "assignment_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        },
        "resource_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        }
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
