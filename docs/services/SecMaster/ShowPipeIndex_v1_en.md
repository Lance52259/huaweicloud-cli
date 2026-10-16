# ShowPipeIndex

This API is used to obtain index information.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}/index`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipe_id
    required    string    path    Pipeline ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowPipeIndex/v1 --cli-profile=profileName --project_id=value --pipe_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "status": "open",
  "timestamp_field": "timestamp"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
