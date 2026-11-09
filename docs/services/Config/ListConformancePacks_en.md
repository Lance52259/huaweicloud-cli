# ListConformancePacks

This API is used to query assignment packages.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/conformance-packs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --conformance_pack_name
    optional    string    query    Specifies the assignment package name.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListConformancePacks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListConformancePacks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "conformance_pack_name": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListConformancePacks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].id
    string    Specifies the ID of an assignment package.
  value.[N].name
    string    Specifies the assignment package name.
  value.[N].stack_id
    string    Specifies the unique ID of a resource stack.
  value.[N].stack_name
    string    Specifies the name of a resource stack.
  value.[N].deployment_id
    string    Specifies the deployment ID.
  value.[N].created_at
    string    Specifies the time when an assignment package was created.
  value.[N].updated_at
    string    Specifies the time when an assignment package was updated.
  value.[N].template_key
    string    The name of a predefined conformance package
  value.[N].template_uri
    string    The OBS address of a conformance package
  value.[N].agency_name
    string    Specifies the agency name.
  value.[N].status
    string    Specifies the deployment status of an assignment package.
  value.[N].error_message
    string    Specifies the error message when you failed to deploy or delete an assignment package.
  value.[N].vars_structure.[N].var_key
    string    Specifies the name of a parameter.
  value.[N].vars_structure.[N].var_value
    object    Specifies the value of a parameter.
  value.[N].created_by
    string    Creator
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
      "created_at": "2023-02-28T09:39:19Z",
      "deployment_id": "deployment_id_1234",
      "error_message": "policy assignments exceed quota",
      "id": "a0123456789",
      "name": "conformance_pack_name-e35r",
      "stack_id": "stack-id-1234",
      "stack_name": "stack-name-1234",
      "status": "CREATE_FAILED",
      "updated_at": "2023-02-28T09:39:19Z",
      "vars_structure": [
        {
          "var_key": "test",
          "var_value": "test"
        }
      ]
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
