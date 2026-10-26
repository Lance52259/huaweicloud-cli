# ShowHtapLtsConfig

This API is used to query LTS configurations of an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/starrocks/instances/logs/lts-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    
    Standard HTAP instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --instance_name
    optional    string    query    **Definition**
    Name of a standard HTAP instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records to be queried.
    
    **Constraints**
    
    N/A
    
    **Range**
    0–100
    
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    
    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. If the value is set to **0**, indicating that the query starts from the first piece of data. The value must be a number but cannot be a negative number.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–10000
    
    **Default Value**
    
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowHtapLtsConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowHtapLtsConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowHtapLtsConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    **Definition**
    Log type.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    **Definition**
    LTS log group ID.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    **Definition**
    LTS log stream ID.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    **Definition**
    Whether LTS configurations are enabled.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].instance.id
    string    **Definition**
    Standard HTAP instance ID, which uniquely identifies an instance.
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
  instance_lts_configs.[N].instance.name
    string    **Definition**
    Name of a standard HTAP instance.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].instance.mode
    string    **Definition**
    
    Standard HTAP instance type.
    
    **Range**
    
    - **Cluster**: cluster
    - **Single**: single-node
  instance_lts_configs.[N].instance.engine_name
    string    **Definition**
    Engine type.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].instance.engine_version
    string    **Definition**
    Engine version.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].instance.status
    string    **Definition**
    Status of a standard HTAP instance.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].instance.enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    
    **Range**
    
    N/A
  instance_lts_configs.[N].instance.enterprise_project_name
    string    **Definition**
    Enterprise project name.
    
    **Range**
    
    N/A
  total_count
    integer    **Definition**
    Number of instances.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "engine_name": "starrocks",
        "engine_version": "2.0.48",
        "enterprise_project_id": "0",
        "enterprise_project_name": "string",
        "id": "4c2614fe03ae4ec28184a277b8c00c03in17",
        "mode": "Cluster",
        "name": "gauss-HTAP",
        "status": "normal"
      },
      "lts_configs": [
        {
          "enabled": false,
          "log_type": "error_log",
          "lts_group_id": "460d8437-9dcb-47d0-8c56-5758f2042272",
          "lts_stream_id": "bad1ca5d-e347-437f-be89-f2e08ce117b8"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
