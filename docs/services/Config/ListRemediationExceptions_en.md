# ListRemediationExceptions

This API is used to query remediation exceptions.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-exception`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --policy_assignment_id
    required    string    path    Specifies the policy assignment ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --resource_id
    optional    string    query    Specifies the resource ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListRemediationExceptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListRemediationExceptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "resource_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListRemediationExceptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].resource_id
    string    Resource ID.
  value.[N].message
    string    The reason for adding an exception.
  value.[N].joined_at
    string    The time when a remediation exception is added.
  value.[N].created_by
    string    The creator of a remediation exception.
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
    "current_count": 2,
    "next_marker": null
  },
  "value": [
    {
      "created_by": "ConfigRemediation",
      "joined_at": "2024-01-17T09:39:19Z",
      "message": "No handling required.",
      "resource_id": "id-001"
    },
    {
      "created_by": "ConfigRemediation",
      "joined_at": "2024-01-17T09:39:19Z",
      "message": "Exceptions added.",
      "resource_id": "id-002"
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
