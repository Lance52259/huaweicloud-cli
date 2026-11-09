# CreateDirectory

Create directories (data standards and code tables).

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/directorys`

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
  --name
    required    string    body    Catalog name.
  --parent_id
    required    string    body    Parent directory ID. The value null is transferred at the first layer. ID string
  --prev_id
    required    string    body    ID of the previous node. Transfer null for the first node. ID string
  --type
    required    string    body    Directory type
    Options:
    - STANDARD_ELEMENT: data standard
    - CODE: code table
  --create_by
    optional    string    body    Creator, which is read-only.
  --create_time
    optional    string    body    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  --description
    optional    string    body    Description.
  --from_public
    optional    boolean    body    Indicates whether the data is from the public layer. This parameter is read-only.
  --id
    optional    string    body    ID. This parameter is optional for creation but mandatory for update. ID string
  --qualified_name
    optional    string    body    Asset name of a catalog. This parameter is read-only.
  --ref_id
    optional    string    body    Associated subject ID, which is a string
  --root_id
    optional    string    body    Root node ID, which is read-only ID string
  --update_by
    optional    string    body    Updater, which is read-only.
  --update_time
    optional    string    body    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateDirectory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateDirectory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_by": "string",
    "create_time": "string",
    "description": "string",
    "from_public": true,
    "id": "string",
    "name": "string",
    "parent_id": "string",
    "prev_id": "string",
    "qualified_name": "string",
    "ref_id": "string",
    "root_id": "string",
    "type": "STANDARD_ELEMENT",
    "update_by": "string",
    "update_time": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.name
    string    Catalog name.
  data.value.description
    string    Description.
  data.value.type
    string    Directory type
    Options:
    - STANDARD_ELEMENT: data standard
    - CODE: code table
  data.value.id
    string    ID. This parameter is optional for creation but mandatory for update. ID string
  data.value.parent_id
    string    Parent directory ID. The value null is transferred at the first layer. ID string
  data.value.prev_id
    string    ID of the previous node. Transfer null for the first node. ID string
  data.value.root_id
    string    Root node ID, which is read-only ID string
  data.value.qualified_name
    string    Asset name of a catalog. This parameter is read-only.
  data.value.from_public
    boolean    Indicates whether the data is from the public layer. This parameter is read-only.
  data.value.create_time
    string    Creation time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.update_time
    string    Update time, which is read-only. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.create_by
    string    Creator, which is read-only.
  data.value.update_by
    string    Updater, which is read-only.
  data.value.ref_id
    string    Associated subject ID, which is a string
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "id": "1036594387779555328",
      "name": "test",
      "parent_id": "1036594387779552389",
      "prev_id": "1036594387779555328",
      "type": "CODE"
    }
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
