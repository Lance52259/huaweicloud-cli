# ListNotebookPractices

This API is used by the tenant-side frontend to retrieve a list of notebook cases. This API is designed for scenarios where you need to view or learn from notebook examples by fetching a case study list. To use this API, you must be logged in and have the necessary viewing permissions. Upon completion of the query, the API returns a list of case studies, including information such as case names, descriptions, and relevant tags. If you lack permissions or an error occurs during the query process, the API will return the corresponding error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/notebooks/practices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**: Language environment for the current API call.
    **Constraints**: This request header is mandatory only for APIs that depend on internationalization information.
    **Range**: N/A.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Definition**: Maximum number of records returned per page.
    **Constraints**: N/A.
    **Range**: [1, 100].
    **Default Value**: **10**.
  --offset
    optional    integer    query    **Definition**: Offset where a query starts.
    **Constraints**: N/A.
    **Range**: [0, 1000000000].
    **Default Value**: **0**.
  --practice_id
    optional    string    query    **Definition**: ID of the case.
    **Constraints**: The case ID is a UUID and must meet the regular expression ^\[0-9a-f]{8}-\[0-9a-f]{4}-\[1-5]\[0-9a-f]{3}-\[89ab]\[0-9a-f]{3}-\[0-9a-f]{12}$.
    **Range**: N/A.
    **Default value**: N/A.
  --sort_dir
    optional    string    query    **Definition**: Instance sorting mode.
    **Constraints**: N/A
    **Range**: The value can be:
    - **ASC**: Ascending order
    - **DESC**: Descending order
    
    **Default Value**: **DESC**
  --sort_key
    optional    string    query    **Definition**: Sorting field. Separate multiple fields with commas (,).
    **Constraints**: N/A
    **Range**: The value can contain at most 128 characters. Only letters, digits, hyphens (-), underscores (_), and commas (,) are allowed.
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListNotebookPractices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListNotebookPractices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "practice_id": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListNotebookPractices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: Positive integers.
  data.[N].description
    string    **Definition**: Case description.
    **Range**: N/A.
  data.[N].flavor_spec_code
    string    **Definition**: Notebook specifications recommended for the case.
    **Range**: N/A.
  data.[N].image_id
    string    **Definition**: Image ID recommended for the case.
    **Range**: N/A.
  data.[N].labels.[N]
    array<string>    **Definition**: Case tags.
    **Range**: N/A.
  data.[N].language
    string    **Definition**: Language of the case.
    **Range**: N/A.
  data.[N].practice_id
    string    **Definition**: Case ID.
    **Range**: N/A.
  data.[N].priority
    integer    **Definition**: Case recommendation score. A higher value indicates a higher recommendation priority.
    **Range**: [0,256]
  data.[N].shared_url
    string    **Definition**: URL (Base64-encoded) of the IPYNB file used by the case in an OBS bucket.
    **Range**: N/A.
  data.[N].status
    string    **Definition**: Case enabling status.
    **Range**: N/A.
  data.[N].title
    string    **Definition**: Case title.
    **Range**: N/A.
  data.[N].volume_size
    integer    **Definition**: Recommended storage size of the case.
    **Range**: Non-negative integers.
  pages
    integer    **Definition**: Total number of pages.
    **Range**: Positive integers.
  size
    integer    **Definition**: Number of records on each page.
    **Range**: Positive integers.
  total
    integer    **Definition**: Total number of records.
    **Range**: Non-negative integers.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 0,
  "data": [
    "string"
  ],
  "pages": 1,
  "size": 20,
  "total": 14
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
