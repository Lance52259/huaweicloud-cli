# ListDocuments

Querying the Custom Job List.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/documents`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --creator
    optional    string    query    Creator
  --document_type
    optional    string    query    Type of Job Executed
    Enumerated value:Public/NORMAL
    The default value is NORMAL.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Pagination parameter: maximum number of records returned on each page
  --name_like
    optional    string    query    Job name (obscure)
  --offset
    optional    string    query    Offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListDocuments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListDocuments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "creator": "value",
    "document_type": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name_like": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListDocuments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].total
    integer    Total Number
  [N].data.[N].document_id
    string    Job UUID
  [N].data.[N].name
    string    Job Name
  [N].data.[N].create_time
    string    Creation time
  [N].data.[N].update_time
    string    Update Time
  [N].data.[N].version
    string    Job version, for example, v1
  [N].data.[N].creator
    string    Creator
  [N].data.[N].modifier
    string    Modifier
  [N].data.[N].enterprise_project_id
    string    Enterprise project ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
