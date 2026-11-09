# CreatePipe

This API is used to create a data pipeline.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --dataspace_id
    required    string    body    Workspace ID.
  --pipe_name
    required    string    body    Data pipeline name. The name must start with a letter and can contain only lowercase letters, digits, and underscores (_). The name cannot end with an underscore (_) or contain consecutive underscores (_). The name cannot start with the reserved prefix **isap_**, **csb_**, **secmaster_**, **sec_**, **s_sec_**, **i_sec_**, **l_sec_**, or **security_**.
  --shards
    required    integer    body    Number of pipeline partitions. One partition is created by default. A maximum of 64 partitions can be created.
  --storage_period
    required    integer    body    Data storage duration, in days. The default value is 30. Value range: 7 to 180. To configure 180 days, submit a service ticket.
  --description
    optional    string    body    Description.
  --mapping.{*}.is_chinese_exist
    optional    boolean    body    Whether non-English characters are contained.
  --mapping.{*}.type
    optional    string    body    **Definition**
    Field type.
    - **text**: full-text index field
    - **keyword**: keyword type, which is used for exact match.
    - **long**: long integer
    - **integer**: integer
    - **double**: double-precision floating point
    - **float**: single-precision floating point
    - **date**: date type
    
    **Constraints**
    N/A
    **Range**
    - text
    - keyword
    - long
    - integer
    - double
    - float
    - date
    
    **Default Value**
    N/A
  --timestamp_field
    optional    string    body    Timestamp.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreatePipe/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreatePipe/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dataspace_id": "string",
    "description": "string",
    "mapping": {
      "{*}": {
        "is_chinese_exist": true,
        "type": "text"
      }
    },
    "pipe_name": "string",
    "shards": 0,
    "storage_period": 7,
    "timestamp_field": "timestamp"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreatePipe/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    User domain ID.
  pipe_id
    string    Pipeline ID.
  pipe_name
    string    Pipeline name.
  pipe_type
    string    Pipeline type. **system-defined**: predefined by the system; **user-defined**: custom pipeline.
  project_id
    string    Project ID.
  shards
    integer    Number of index shards.
  storage_period
    integer    Index storage duration, measured in days.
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
### Error response example (HTTP 400)

```json
{
  "error_code": "SecMaster.00000001",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SecMaster.00000012",
  "error_msg": "Permission denied!"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SecMaster.00000001",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SecMaster.00000008",
  "error_msg": "System inner error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
