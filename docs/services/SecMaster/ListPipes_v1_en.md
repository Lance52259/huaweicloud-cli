# ListPipes

This API is used to obtain the data pipeline list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes`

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
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --pipe_id
    optional    string    query    Pipeline ID.
  --pipe_name
    optional    string    query    pipe name
  --pipe_type
    optional    string    query    Data pipeline type. The value can be **system-defined** or **user-defined**.
  --sort_dir
    optional    string    query    Sorting order.
  --sort_key
    optional    string    query    Sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListPipes/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListPipes/v1 --skeleton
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
    "limit": 1,
    "offset": 1,
    "pipe_id": "value",
    "pipe_name": "value",
    "pipe_type": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListPipes/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Data space ID.
  records.[N].dataspace_name
    string    Data space name.
  records.[N].description
    string    Description.
  records.[N].domain_id
    string    Account ID.
  records.[N].pipe_id
    string    Data pipeline ID.
  records.[N].pipe_name
    string    Data pipeline name.
  records.[N].pipe_type
    string    Data pipeline type. The value can be **system-defined** or **user-defined**.
  records.[N].project_id
    string    Project ID.
  records.[N].shards
    integer    Number of partitions. One partition is created by default. A maximum of 64 partitions can be created.
  records.[N].storage_period
    integer    Data storage duration, in days. The default value is 30. The value ranges from 1 to 3,600.
  records.[N].update_by
    string    Updater.
  records.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "create_by": "test_user",
      "create_time": 1754998254580,
      "description": "test123",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "pipe_name": "cp1_0812",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_by": "test_user",
      "update_time": 1768383768886
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
