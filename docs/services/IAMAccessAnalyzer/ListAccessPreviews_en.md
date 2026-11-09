# ListAccessPreviews

Retrieve a list of preview access.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}/access-previews`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --limit
    optional    integer    query    Maximum number of results on a page
  --marker
    optional    string    query    Page marker
```

## Examples

```bash
hcloud IAMAccessAnalyzer ListAccessPreviews --cli-profile=profileName --analyzer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_previews.[N].access_preview_id
    string    Unique identifier of an access preview
  access_previews.[N].analyzer_id
    string    Unique identifier of an analyzer
  access_previews.[N].created_at
    string    Time when the access preview was created
  access_previews.[N].status
    string    Status of an access preview.
    - **creating**: The preview is being created.
    - **completed**: The preview is created.
    - **failed**: Failed to create the preview.
  access_previews.[N].status_reason.code
    string    Reason for the status of an access preview
  page_info.current_count
    integer    Number of items on the current page
  page_info.next_marker
    string    If present, it indicates that the available output is more than the output contained in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this operation until the next_marker response returns null.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_previews": [
    {
      "access_preview_id": "{access_preview_id}",
      "analyzer_id": "{analyzer_id}",
      "created_at": "2023-09-07T08:35:41.997Z",
      "status": "completed"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
