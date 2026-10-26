# ListPrivateModules

List Private Modules (ListPrivateModules)

List all your private modules of the current account (domain) at the current region.

  * You can use sort_key and sort_dir as keywords to sort the returned results by creation time (create_time). The number of sort_key values must be the same as that of sort_dir values. Otherwise, error code 400 is returned. If sort_key and sort_dir are not assigned, results are sorted by creation time in descending order by default.
  * If there is no private module, an empty list will be returned.
  * To query all versions of a module, call ListModuleVersions.
  * Support pagination. If there is next_marker in the response, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to get the next part of the outputs. You should repeat this until the next_marker response is set to null.

ListPrivateModules returns only the summary information. (You can obtain details about the summary information by referring to ListPrivateModulesResponseBody.) For detailed module metadata, call ShowPrivateModuleMetadata.

- Service: AOS (AOS)
- API Version: v1
- Request: `GET /v1/private-modules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Client-Request-Id
    required    string    header    A unique request ID is specified by a user to locate a request. UUID is recommended.
  --limit
    optional    integer    query    The maximum number of results to return per page
  --marker
    optional    string    query    Pagination marker. When a single page cannot return all results, the previous request will return a next_marker to indicate there are more pages. Users can place the value of next_marker here to query information from the next page. This marker can only be used for requests with the same parameters as the previous request. If not specified, the query will start from the first page by default.
  --sort_dir
    optional    array<string>    query    Specify an ascending or descending order.
      * `asc`: ascending order
      * `desc`: descending order
  --sort_key
    optional    array<string>    query    Sorting field. Only create_time is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOS ListPrivateModules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOS ListPrivateModules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOS ListPrivateModules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  modules.[N]
    array<string>    A list of private modules. By default, these modules are sorted in ascending order of the creation time.
  page_info.next_marker
    string    Forward pagination identifier. Marker for the next set of results. If present, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to get the next part of the outputs. You should repeat this until the next_marker response is set to null.
  page_info.previous_marker
    string    Backward pagination identifier.
  page_info.current_count
    integer    The number of items returned on current page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "modules": [
    {
      "create_time": "2024-12-11T08:03:58.074Z",
      "module_description": "My First Hello World Module Description",
      "module_id": "f518d58a-dbcc-410e-bb2a-46f2a095fae5",
      "module_name": "test-limit_vpc_resource-module20241211160229906936",
      "update_time": "2024-12-11T08:03:58.074Z"
    },
    {
      "create_time": "2024-12-11T08:03:54.790Z",
      "module_description": "My Second Hello World Module Description",
      "module_id": "d9aa59c0-cf2a-4393-8bc5-682f105a8dc8",
      "module_name": "test-limit_vpc_resource-module20241211160149712793",
      "update_time": "2024-12-11T08:03:54.790Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "zxc1oHc08HcCmypYGTsOoRcvoHUvHRUAW5NOSnc1oHc08HcCPZrwP5NOeTlRiukJgtGxeujJeuGwGIihaIUCmypYGTsOtqvKPr2xmH8fPqpGWyQ0axGwGZp9aqvx8pQ7m5FvGTsJiKk7gtNFiuaxetdRCks="
  }
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 429)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
