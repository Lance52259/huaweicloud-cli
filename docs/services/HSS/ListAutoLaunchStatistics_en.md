# ListAutoLaunchStatistics

This API is used to query the automatic startup information. The startup type and number of servers can be queried based on the automatic startup name.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/auto-launch/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --name
    optional    string    query    **Definition**
    Auto-started item name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --type
    optional    string    query    **Definition**
    Auto-started item type.
    **Constraints**
    N/A
    **Range**
    - **0**: auto-started service
    - **1**: scheduled task
    - **2**: preloaded dynamic library
    - **3**: run registry key
    - **4**: startup folder
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS ListAutoLaunchStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAutoLaunchStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud HSS ListAutoLaunchStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].name
    string    **Definition**
    Auto-started item name.
    **Range**
    The value contains 1 to 256 characters.
  data_list.[N].type
    string    **Definition**
    Auto-started item type.
    **Range**
    - **0**: auto-started service
    - **1**: scheduled task
    - **2**: preloaded dynamic library
    - **3**: run registry key
    - **4**: startup folder
  data_list.[N].num
    integer    **Definition**
    Number of servers having auto-started items.
    **Range**
    The value range is 0 to 10,000.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "name": "S12hostguard",
      "num": 5,
      "type": "0"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
