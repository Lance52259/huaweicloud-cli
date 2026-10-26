# ListStoredQueries

List Resource Query Language

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/stored-queries`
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
  --name
    optional    string    query    Specifies the ResourceQL name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ListStoredQueries --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListStoredQueries --skeleton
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
    "name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ListStoredQueries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    array    Specifies the list of advanced queries.
  value.created
    string    Specifies the ResourceQL creation time.
  value.description
    string    Specifies the ResourceQL description.
  value.expression
    string    Specifies the ResourceQL expression.
  value.id
    string    ResourceQL ID
  value.name
    string    Specifies the ResourceQL name.
  value.type
    string    Indicates a customized query type. The options are account and aggregator.
  value.updated
    string    Specifies the time when ResourceQL is updated.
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
      "created": "string",
      "description": "string",
      "expression": "string",
      "id": "string",
      "name": "string",
      "type": "account",
      "updated": "string"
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
