# ListDirectories

Obtains all directories (data standards and code tables).

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/directorys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --type
    required    string    query    Obtain the data in the directory. If there are subdirectories, obtain the data in all subdirectories.
    Options:
    - CODE: code table directory
    - STANDARD_ELEMENT: data standard directory
  --limit
    optional    integer    query    Number of records to be queried on each page, that is, Y records to be queried. The default value is 50, and the value range is [1,100].
  --offset
    optional    integer    query    Start coordinate of the query, that is, the number of skipped data records. The value can only be 0 or an integer multiple of limit. If the value does not meet the requirement, the value is rounded down. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDirectories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDirectories --skeleton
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
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDirectories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.[N].name
    string    Catalog name.
  data.value.[N].description
    string    Description.
  data.value.[N].type
    string    Directory type
    Options:
    - STANDARD_ELEMENT: data standard
    - CODE: code table
  data.value.[N].id
    string    ID. This parameter is optional for creation but mandatory for update. ID string
  data.value.[N].parent_id
    string    Parent directory ID. The value null is transferred at the first layer. ID string
  data.value.[N].prev_id
    string    ID of the previous node. Transfer null for the first node. ID string
  data.value.[N].root_id
    string    Root node ID, which is read-only ID string
  data.value.[N].qualified_name
    string    Asset name of a catalog. This parameter is read-only.
  data.value.[N].from_public
    boolean    Indicates whether the data is from the public layer. This parameter is read-only.
  data.value.[N].create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.[N].update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.[N].create_by
    string    Creator, which is read-only.
  data.value.[N].update_by
    string    Updater, which is read-only.
  data.value.[N].ref_id
    string    Associated subject ID, which is a string
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": [
      {
        "id": "1036594387779555328",
        "name": "test",
        "parent_id": "1036594387779552389",
        "prev_id": "1036594387779555328",
        "type": "CODE"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
