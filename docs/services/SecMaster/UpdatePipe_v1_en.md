# UpdatePipe

This API is used to modify a data pipeline.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipe_id
    required    string    path    Pipeline ID.
  --workspace_id
    required    string    path    Workspace ID.
  --description
    optional    string    body    Description.
  --shards
    optional    integer    body    Number of partitions. One partition is created by default. A maximum of 10 partitions can be created.
  --storage_period
    optional    integer    body    Data storage duration, in days. The default value is 30. The value ranges from 1 to 3,600.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdatePipe/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdatePipe/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "shards": 0,
    "storage_period": 0
  },
  "path": {
    "pipe_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdatePipe/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_by
    string    Creator.
  create_time
    integer    Creation time.
  dataspace_id
    string    Data space ID.
  dataspace_name
    string    Data space name.
  description
    string    Description.
  domain_id
    string    Account ID.
  pipe_id
    string    Data pipeline ID.
  pipe_name
    string    Data pipeline name.
  pipe_type
    string    Data pipeline type. The value can be **system-defined** or **user-defined**.
  project_id
    string    Project ID.
  shards
    integer    Number of partitions. One partition is created by default. A maximum of 64 partitions can be created.
  storage_period
    integer    Data storage duration, in days. The default value is 30. The value ranges from 1 to 3,600.
  update_by
    string    Updater.
  update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "create_time": 1584883694354,
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "dataspace_name": "dataspace-01",
  "description": "test pipe",
  "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
  "pipe_id": "b22106ba-bede-453c-8488-b60c70bd6aed",
  "pipe_name": "pipe-01",
  "pipe_type": "system-defined",
  "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "shards": 3,
  "storage_period": 30,
  "update_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "update_time": 1584883694354
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
