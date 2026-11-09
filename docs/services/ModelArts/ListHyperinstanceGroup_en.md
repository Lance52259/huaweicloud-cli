# ListHyperinstanceGroup

This API is used to obtain the hyper instance group details list.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/hyperinstance/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**：Number of records on each page.
    **Constraints**：N/A
    **Range**：[10,20,50]
    **Default**：10
  --offset
    optional    integer    query    **Definition**：Start offset of the records on each page.
    **Constraints**：N/A
    **Range**：N/A
    **Default**：0
  --sort_dir
    optional    string    query    **Definition**：Sorting mode.
    **Constraints**：N/A
    **Range**：
    - ASC：ascending order.
    - DESC：descending order.
    **Default**：DESC
  --sort_key
    optional    string    query    **Definition**：Sorting field. Separate multiple fields with commas (,).
    **Constraints**：N/A
    **Range**：The value can contain a maximum of 128 characters. Letters, digits, hyphens (-), underscores (_), and commas (,) are allowed.
    **Default**：N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListHyperinstanceGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListHyperinstanceGroup --skeleton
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
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListHyperinstanceGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: 1 to 2097152
  pages
    integer    **Definition**: Total number of pages.
    **Range**: 1 to 2097152
  size
    integer    **Definition**: Number of records on each page. Maximum number of instances returned on each page. The value of this parameter directly affects the amount of returned data. You can adjust the value to optimize the query performance or increase the information volume of a single request.
    **Range**: 1 to 1024
  total
    integer    **Definition**: Total number of records. Total number of instances that meet the search criteria. This field is used to learn the overall data scale.
    **Range**: 1 to 2147483647
  data.[N].id
    string    **Definition**: Hyper instance group ID.
    **Default Value**: N/A
  data.[N].name
    string    **Definition**: Name of a hyperinstance group.
    **Default Value**: N/A
  data.[N].npu_count_limit
    integer    **Definition**: Maximum number of NPUs.
    **Default Value**: N/A
  data.[N].npu_count
    integer    **Definition**: Number of NPUs.
    **Default Value**: N/A
  data.[N].hyperinstance_cluster_id
    string    **Definition**: Supernode cluster ID.
    **Default Value**: N/A
  data.[N].created_at
    integer    **Definition**: Creation time.
    **Default Value**: N/A
  data.[N].updated_at
    integer    **Definition**: Update time.
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 1,
  "data": [
    {
      "created_at": 1793063586,
      "hyperinstance_cluster_id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
      "id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
      "name": "test-hyperinstance-group",
      "npu_count": 4,
      "npu_count_limit": 8,
      "updated_at": 1793063586
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
