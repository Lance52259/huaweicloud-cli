# ListProjectTags

Queries all tags of a tenant.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    optional    string    query    Queries tags by tag key. If both the key and value are transferred, the query succeeds on either match.
  --limit
    optional    integer    query    Pagination query. The value ranges from 0 to 1,000 and defaults to **1,000**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --value
    optional    string    query    Queries tags by tag value. If both the key and value are transferred, the query succeeds on either match.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListProjectTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListProjectTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "key": "value",
    "limit": 1,
    "offset": 1,
    "value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListProjectTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
  tags.[N].values.[N]
    array<string>    Tag value.
  totalCount
    integer    Total number of tags.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "string",
      "values": [
        "string"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
