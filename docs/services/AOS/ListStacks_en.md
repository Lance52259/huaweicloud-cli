# ListStacks

ListStacks

This API lists all stacks in current region.

  * Stacks are sorted by creation time in descending order so that the stack created latest is displayed at the front.
  * If no stacks are available, a list of empty value will be returned.
  * Support pagination. If there is next_marker in the response, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to get the next part of the outputs. You should repeat this until the next_marker response is set to null.
ListStacks returns only the summary information, ListStacksResponseBody returns details, and GetStackMetadata returns detailed metadata of stacks.

- Service: AOS (AOS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/stacks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Client-Request-Id
    required    string    header    A unique request ID is specified by a user to locate a request. UUID is recommended.
  --limit
    optional    integer    query    The maximum number of results to return per page
  --marker
    optional    string    query    Pagination marker. When a single page cannot return all results, the previous request will return a next_marker to indicate there are more pages. Users can place the value of next_marker here to query information from the next page. This marker can only be used for requests with the same parameters as the previous request. If not specified, the query will start from the first page by default.
```

## Examples

```bash
hcloud AOS ListStacks --cli-profile=profileName --project_id=value --Client-Request-Id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  stacks.[N]
    array<string>    Stack list. Stacks are sorted by creation time in descending order. The one created latest is displayed on the top.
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
  "stacks": [
    {
      "create_time": "2023-05-17T07:34:22Z",
      "description": "my second stack",
      "stack_id": "4d4f4ece-b291-4c71-8083-bec9b8a44de0",
      "stack_name": "my_second_stack",
      "status": "DEPLOYMENT_COMPLETE",
      "update_time": "2023-05-17T07:34:44Z"
    },
    {
      "create_time": "2023-05-17T07:34:06Z",
      "description": "my second stack",
      "stack_id": "e830c288-ee34-48c0-ba6b-a0e6f6b48d3e",
      "stack_name": "my_first_stack",
      "status": "CREATION_COMPLETE",
      "update_time": "2023-05-17T07:34:28Z"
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
