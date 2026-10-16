# ListPrivateHooks

ListPrivateHooks

This API lists all private hooks of the current account (domain) at the current region.
  
  * You can use sort_key and sort_dir as keywords to sort the returned results by creation time (create_time). The number of sort_keys must be the same as that of sort_dirs. Otherwise, error code 400 is returned. If sort_key and sort_dir are not assigned, results are sorted by creation time in descending order by default.
  * If there is no private hook, an empty list will be returned.
  * The specific information returned can be found in ListPrivateHooksResponseBody.
  * Support pagination. If there is next_marker in the response, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to get the next part of the outputs. You should repeat this until the next_marker response is set to null.

- Service: AOS (AOS)
- API Version: v1
- Request: `GET /v1/private-hooks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --Client-Request-Id
    required    string    header    Unique request ID. It is specified by a user and is used to locate a request. UUID is recommended.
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

1. Run `hcloud AOS ListPrivateHooks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOS ListPrivateHooks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud AOS ListPrivateHooks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hooks.[N]
    array<string>    Private hooks, sorted by creation time in descending order by default.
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
  "hooks": [
    {
      "configuration": {
        "failure_mode": "WARN",
        "target_stacks": "NONE"
      },
      "create_time": "2024-06-01T01:00:00.000Z",
      "default_version": "1.2.3",
      "hook_description": "Test Hook1 Description",
      "hook_id": "5009b614-184f-fdd0-2d29-a376b76184b6",
      "hook_name": "test-hook-name-1",
      "update_time": "2024-06-01T02:00:00.000Z"
    },
    {
      "configuration": {
        "failure_mode": "WARN",
        "target_stacks": "NONE"
      },
      "create_time": "2024-05-01T01:00:00.000Z",
      "default_version": "1.2.3",
      "hook_description": "Test Hook2 Description",
      "hook_id": "55a69e5a-6563-5358-86a0-e4be65312680",
      "hook_name": "test-hook-name-2",
      "update_time": "2024-05-01T02:00:00.000Z"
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
