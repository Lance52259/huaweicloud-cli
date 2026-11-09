# DeleteIsolatedFile

This API is used to delete isolated files.

- Service: HSS (HSS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/event/isolated-file`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --data_list.[N].file_attr
    required    string    body    **Definition**
    System attributes of a file (such as read and write permissions, hidden attributes, and execution permissions).
    **Range**
    The value can contain 1 to 256 characters.
  --data_list.[N].file_hash
    required    string    body    **Definition**
    File hash.
    **Range**
    The value can contain 1 to 256 characters.
  --data_list.[N].file_path
    required    string    body    **Definition**
    File path.
    **Range**
    The value can contain 1 to 256 characters.
  --data_list.[N].host_id
    required    string    body    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS DeleteIsolatedFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS DeleteIsolatedFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_list": [
      {
        "file_attr": "33261",
        "file_hash": "4845dbb7c2e3e064d88d844cd23883703b02c31dbc7be8cfee84e291eca5cb7e",
        "file_path": "/root",
        "host_id": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS DeleteIsolatedFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
