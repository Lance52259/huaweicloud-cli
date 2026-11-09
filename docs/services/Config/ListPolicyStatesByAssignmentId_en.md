# ListPolicyStatesByAssignmentId

This API is used to query all compliance results of resources evaluated based on a policy assignment ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/policy-states`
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
  --compliance_state
    optional    string    query    Specifies the compliance status.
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

Run `hcloud Config ListPolicyStatesByAssignmentId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListPolicyStatesByAssignmentId --skeleton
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
    "compliance_state": "value",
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
hcloud Config ListPolicyStatesByAssignmentId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].domain_id
    string    Specifies the user ID.
  value.[N].region_id
    string    Specifies the ID of the region that the resource belongs to.
  value.[N].resource_id
    string    Specifies the resource ID.
  value.[N].resource_name
    string    Specifies the resource name.
  value.[N].resource_provider
    string    Specifies the cloud service name.
  value.[N].resource_type
    string    Specifies the resource type.
  value.[N].trigger_type
    string    Specify the trigger type. The options are "resource" and "period"
  value.[N].compliance_state
    string    Specifies the compliance status.
  value.[N].policy_assignment_id
    string    Specifies the policy assignment ID.
  value.[N].policy_assignment_name
    string    Specifies the policy assignment name.
  value.[N].policy_definition_id
    string    Specifies the policy ID.
  value.[N].evaluation_time
    string    Specifies the compliance evaluation time.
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
      "domain_id": "059b5c937100d3e40ff0c00a7675a0a0",
      "evaluation_time": 1605776482523,
      "policy_assignment_id": "5fb618a726a24c53767fa049",
      "policy_assignment_name": "policy-assignment-test1",
      "policy_definition_id": "5fa265c0aa1e6afc05a0ff07",
      "region_id": "cn-north-4",
      "resource_id": "010d95bd-87cd-4f22-ac00-db7fba7d927e",
      "resource_name": "ecs-cc-image-test1",
      "resource_provider": "ecs",
      "resource_type": "cloudservers"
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
