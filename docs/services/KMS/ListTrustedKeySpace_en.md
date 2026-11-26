# ListTrustedKeySpace

This API is used to query the key space list.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/kms/key-spaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keyspace_id
    optional    string    query    **Definition**
    Key space ID, which is used for filtering.
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    Pagination parameter, which specifies the number of records displayed on each page.
    **Constraints**
    The value must be a number.
    **Range**
    1-100
    **Default Value**
    **50**
  --marker
    optional    string    query    **Definition**
    Pagination parameter, which indicates the next page.
    **Constraints**
    The value must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    optional    integer    query    **Definition**
    Key space type, which is used for filtering.
    **Constraints**
    The value must be a number.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS ListTrustedKeySpace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ListTrustedKeySpace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "keyspace_id": "value",
    "limit": "value",
    "marker": "value",
    "type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS ListTrustedKeySpace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info.next_marker
    string    **Definition**
    Marker of the next page.
    **Range**
    N/A
  page_info.current_count
    integer    **Definition**
    Number of records displayed on the current page.
    **Range**
    N/A
  keyspaces.[N].keyspace_id
    string    **Definition**
    Key space ID.
    **Range**
    N/A
  keyspaces.[N].keyspace_name
    string    **Definition**
    Key space name.
    **Range**
    N/A
  keyspaces.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    N/A
  keyspaces.[N].type
    integer    **Definition**
    Key space type.
    **Range**
    N/A
  keyspaces.[N].state
    integer    **Definition**
    Key space status.
    **Range**
    **1**: enabled; **2**: frozen
  keyspaces.[N].description
    string    **Definition**
    Key space description.
    **Range**
    N/A
  keyspaces.[N].created_by
    string    **Definition**
    Key space creator.
    **Range**
    N/A
  keyspaces.[N].create_time
    string    **Definition**
    Key space creation time.
    **Range**
    N/A
  keyspaces.[N].last_modify_time
    string    **Definition**
    Last update time of the key space.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keyspaces": [
    "string"
  ],
  "page_info": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
