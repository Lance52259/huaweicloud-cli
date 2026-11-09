# UpdatePipeIndex

This API is used to modify indexes.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}/index`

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
  --pipe_id
    required    string    body    Data pipeline ID.
  --status
    required    string    body    Index status. The value can be **open** or **closed**.
  --timestamp_field
    required    string    body    Timestamp field name.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdatePipeIndex/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdatePipeIndex/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "mapping": {
      "{*}": {
        "is_chinese_exist": true,
        "type": "text"
      }
    },
    "pipe_id": "string",
    "status": "open",
    "timestamp_field": "string"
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
hcloud SecMaster UpdatePipeIndex/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  mapping.{*}.is_chinese_exist
    boolean    Whether non-English characters are contained.
  mapping.{*}.type
    string    **Definition**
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
  pipe_id
    string    Data pipeline ID.
  status
    string    Index status. The value can be **open** or **closed**.
  timestamp_field
    string    Timestamp field name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "mapping": {
    "key1": {
      "type": "keyword"
    },
    "key2": {
      "properties": {
        "key3": {
          "is_chinese_exist": true,
          "type": "text"
        },
        "key4": {
          "type": "long"
        }
      }
    }
  },
  "pipe_id": "b22106ba-bede-453c-8488-b60c70bd6aed",
  "status": "closed",
  "timestamp_field": "timestamp"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
