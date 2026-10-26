# ListStackSets

ListStackSets

This API lists all stack sets of the current account (domain) at the current region.

* You can use filter to find stack sets with a specified permission model (permission_model).
* You can use sort_key and sort_dir as keywords to sort the returned results by creation time (create_time). The number of sort_keys must be the same as that of sort_dirs. Otherwise, error code 400 is returned. If sort_key and sort_dir are not assigned, results are sorted by creation time in descending order by default.
* Currently, all stack sets are returned. Pagination is not supported.
* If there is no stack set, an empty list will be returned.
* Support pagination. If there is next_marker in the response, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to get the next part of the outputs. You should repeat this until the next_marker response is set to null.

- Service: RFS (RFS)
- API Version: v1
- Request: `GET /v1/stack-sets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Client-Request-Id
    required    string    header    Unique request ID. It is specified by a user and is used to locate a request. UUID is recommended.
  --call_identity
    optional    string    query    This parameter is only supported when the stack set permission model is SERVICE_MANAGED. Specify whether you are acting as an account administrator in the organization's management account or as a delegated administrator in a member account. By default, SELF is specified.
    Use SELF for stack sets with self-managed permissions.
    
    No matter what call identity is specified, the stack set involved in request is always belonging to management account.
      * `SELF` - Invoked as the management account.
      * `DELEGATED_ADMIN` - Invoked as a delegated administrator account. User account must be registered as a delegated administrator in the management account.
  --filter
    optional    string    query    Filter condition.
    
    * The AND operator is defined by commas (,).
    * The OR operator is defined using a vertical bar (|). The OR operator has a higher priority than the AND operator.
    * Parentheses are not supported.
    * The filter operator only supports the equal sign (=).
    * The filter parameter name and value can contain only letters, digits, and underscores (_).
    * Semicolons (;) are not allowed in filter criteria. If semicolons (;) are used, the filter criteria will be invalid.
    * A filter parameter can be related to only one AND condition. Multiple OR conditions in an AND condition can be related to only one filter criterion.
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

Run `hcloud RFS ListStackSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RFS ListStackSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "call_identity": "value",
    "filter": "value",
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
hcloud RFS ListStackSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  stack_sets.[N]
    array<string>    Stack sets.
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
  "page_info": {
    "current_count": 2,
    "previous_marker": "zxc1oHc08HcCmypYGTsOoRcvoHUvHRUAW5NOSnc1oHc08HcCPZrwP5NOeTlRiukJgtGxeujJeuGwGIihaIUCmypYGTsOtqvKPr2xmH8fPqpGWyQ0axGwGZp9aqvx8pQ7m5FvGTsJiKk7gtNFiuaxetdRCks="
  },
  "stack_sets": [
    {
      "create_time": "2023-05-15T15:39:25.751Z",
      "permission_model": "SELF_MANAGED",
      "stack_set_description": "my first stack set",
      "stack_set_id": "f689e9fd-97e7-4185-bd8a-7d5f708d45d7",
      "stack_set_name": "my_first_stack_set",
      "status": "IDLE",
      "update_time": "2023-05-15T16:39:25.751Z"
    },
    {
      "create_time": "2023-05-15T14:39:25.210Z",
      "permission_model": "SELF_MANAGED",
      "stack_set_description": "my second stack set",
      "stack_set_id": "b3e7e15f-f96b-4190-94f4-bb8120f8c4dc",
      "stack_set_name": "my_second_stack_set",
      "status": "OPERATION_IN_PROGRESS",
      "update_time": "2023-05-15T15:39:25.233Z"
    }
  ]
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
