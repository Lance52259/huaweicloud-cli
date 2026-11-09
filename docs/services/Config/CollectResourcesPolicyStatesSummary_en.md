# CollectResourcesPolicyStatesSummary

This API is used to query resource compliance summary.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/resources/policy-states/summary`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CollectResourcesPolicyStatesSummary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CollectResourcesPolicyStatesSummary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CollectResourcesPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].compliance_state
    string    Specifies the resource compliance status.
  value.[N].resource.resource_id
    string    Specifies the resource ID.
  value.[N].resource.resource_name
    string    Specifies the resource name.
  value.[N].resource.resource_provider
    string    Specifies the provider name.
  value.[N].resource.resource_type
    string    Specifies the resource type.
  value.[N].resource.region_id
    string    Specifies the region ID.
  value.[N].resource.domain_id
    string    Specifies the ID of the user that the resource belongs to.
  value.[N].results.resource_details.compliant_count
    integer    Specifies the number of compliant resources.
  value.[N].results.resource_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  value.[N].results.assignment_details.compliant_count
    integer    Specifies the number of compliant resources.
  value.[N].results.assignment_details.non_compliant_count
    integer    Specifies the number of non-compliant resources.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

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
