# ListInstanceRepositories

Get List of Artifact Repositories

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of items to return, default is 10, maximum is 100. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --name
    optional    string    query    Fuzzy search by repository name or namespace name
  --namespace_id
    optional    integer    query    Namespace ID
  --namespace_ids
    optional    string    query    Filter by multiple namespace IDs. Separate multiple IDs with English commas. Note: namespace_id and namespace_ids cannot be used together.
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --order_column
    optional    string    query    Sorting field, supports created_at, updated_at, default is created_at
  --order_type
    optional    string    query    Sorting method, supports desc, asc, default desc
  --tags
    optional    string    query    Filter by resource tags. Separate multiple tags with English commas. A maximum of 20 tags can be used for filtering at the same time. The format is key1=value1,key2=value2. If the tag key or value contains the special character =, replace = with %3D before sending the request. Note: If you use the curl command to send the request, replace = with %253D (that is, the % in %3D is encoded as %25) and send the request again.
  --with_tag
    optional    boolean    query    Whether to return the tags of the repository
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceRepositories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceRepositories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "namespace_id": 1,
    "namespace_ids": "value",
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "tags": "value",
    "with_tag": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceRepositories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of repositories
  repositories.[N].id
    integer    Repository ID
  repositories.[N].name
    string    Repository name
  repositories.[N].namespace_name
    string    Namespace name
  repositories.[N].namespace_id
    integer    Namespace ID
  repositories.[N].tag_count
    integer    Number of artifact versions in the repository
  repositories.[N].pull_count
    integer    Total number of downloads
  repositories.[N].artifact_count
    integer    Total number of artifact packages
  repositories.[N].description
    string    Description
  repositories.[N].created_at
    string    Creation time
  repositories.[N].updated_at
    string    Update time
  repositories.[N].tags.[N].key
    string    Tag key, up to 128 Unicode characters.
  repositories.[N].tags.[N].value
    string    Tag value, up to 255 Unicode characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "repositories": [
    {
      "artifact_count": 12,
      "created_at": "2020-09-19T01:39:58.326Z",
      "description": "test",
      "id": 158,
      "name": "ccccc/test",
      "namespace_id": 36,
      "pull_count": 12,
      "tag_count": 1,
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "updated_at": "2020-10-27T07:28:04.051Z"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
