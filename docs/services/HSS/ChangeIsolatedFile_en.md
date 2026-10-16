# ChangeIsolatedFile

This API is used to restore isolated files.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/event/isolated-file`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --data_list.[N].file_attr
    optional    string    body    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  --data_list.[N].file_hash
    optional    string    body    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  --data_list.[N].file_path
    optional    string    body    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  --data_list.[N].host_id
    optional    string    body    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
```

## Examples

1. Run `hcloud HSS ChangeIsolatedFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangeIsolatedFile --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data_list": [
      {
        "file_attr": "value",
        "file_hash": "value",
        "file_path": "value",
        "host_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ChangeIsolatedFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
