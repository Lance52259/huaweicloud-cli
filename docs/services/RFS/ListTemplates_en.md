# ListTemplates

ListTemplates

This API lists all your templates at the current region.

  * By default, the templates are sorted by creation time. The template created latest is displayed on the top.
  * If no template is available, an empty list will be returned.
  * To obtain details about template versions, call ListTemplateVersions.
  * Support pagination. If there is next_marker in the response, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to get the next part of the outputs. You should repeat this until the next_marker response is set to null.

ListTemplates returns only summaries of templates. You can obtain details about the summaries by referring to ListTemplatesResponseBody. For details about a particular template, call ShowTemplateMetadata.

- Service: RFS (RFS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Client-Request-Id
    required    string    header    Unique request ID. It is specified by a user and is used to locate a request. UUID is recommended.
  --limit
    optional    integer    query    The maximum number of results to return per page
  --marker
    optional    string    query    Pagination marker. When a single page cannot return all results, the previous request will return a next_marker to indicate there are more pages. Users can place the value of next_marker here to query information from the next page. This marker can only be used for requests with the same parameters as the previous request. If not specified, the query will start from the first page by default.
```

## Examples

```bash
hcloud RFS ListTemplates --cli-profile=profileName --project_id=value --Client-Request-Id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  templates.[N]
    array<string>    Template list.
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
  "templates": [
    {
      "create_time": "2023-05-09T08:00:00Z",
      "latest_version_description": "Latest version description",
      "latest_version_id": "V10",
      "template_description": "Template description",
      "template_id": "69f8d5ea-eaa4-4a3b-a96d-bae9230e97c8",
      "template_name": "my_first_template",
      "update_time": "2023-05-09T09:00:00Z"
    },
    {
      "create_time": "2023-05-09T09:00:00Z",
      "latest_version_description": "Latest version description",
      "latest_version_id": "V10",
      "template_description": "Description",
      "template_id": "69f8d5ea-eaa4-4a3b-a96d-bae9230e97c9",
      "template_name": "my_second_template",
      "update_time": "2023-05-09T10:00:00Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
