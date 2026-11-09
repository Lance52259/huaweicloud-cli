# ListConformancePackComplianceDetailsByPackId

This API is used to query the details about compliance results of resources evaluated by assignments in an assignment package.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/conformance-packs/{{conformance_pack_id}}/compliance/details`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --conformance_pack_id
    required    string    path    Specifies the ID of an assignment package.
  --domain_id
    required    string    path    Specifies the domain ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --policy_assignment_name
    optional    string    query    Specifies the assignment name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListConformancePackComplianceDetailsByPackId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListConformancePackComplianceDetailsByPackId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "conformance_pack_id": "value",
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "policy_assignment_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListConformancePackComplianceDetailsByPackId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].policy_assignment_id
    string    Specifies the assignment ID.
  value.[N].policy_assignment_name
    string    Specifies the assignment name.
  value.[N].resource_id
    string    Specifies the ID of a resource to be evaluated.
  value.[N].compliance_state
    string    Specifies the compliance result of an assignment.
  value.[N].evaluation_time
    string    Specifies the time for evaluating resources.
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
      "evaluation_time": 1667378537566,
      "policy_assignment_id": "p0123456789",
      "policy_assignment_name": "policy_assignment_name-0709",
      "resource_id": "ecs_001"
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
