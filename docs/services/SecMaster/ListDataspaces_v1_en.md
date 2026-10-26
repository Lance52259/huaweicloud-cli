# ListDataspaces

This API is used to obtain the data space list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/dataspaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --dataspace_id
    optional    string    query    Data space ID.
  --dataspace_name
    optional    string    query    dataspace name
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --sort_dir
    optional    string    query    Sorting order.
  --sort_key
    optional    string    query    Sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListDataspaces/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListDataspaces/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataspace_id": "value",
    "dataspace_name": "value",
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
hcloud SecMaster ListDataspaces/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Quantity.
  records.[N].create_by
    string    Creator.
  records.[N].create_time
    integer    Creation time.
  records.[N].dataspace_id
    string    Workspace ID.
  records.[N].dataspace_name
    string    Workspace name.
  records.[N].dataspace_type
    string    Data space type. The value can be **system-defined** or **user-defined**.
  records.[N].description
    string    Description.
  records.[N].domain_id
    string    Account ID.
  records.[N].project_id
    string    Project ID.
  records.[N].region_id
    string    region ID
  records.[N].update_by
    string    Updater.
  records.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "records": [
    {
      "create_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
      "create_time": 1584883694354,
      "dataspace_id": "a00106ba-xxxx-xxxx-8488-xxxxxxxxxxxx",
      "dataspace_name": "dataspace-01",
      "dataspace_type": "system-defined",
      "description": "test dataspace",
      "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
      "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
      "region_id": "region_c",
      "update_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
      "update_time": 1584883694354
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
