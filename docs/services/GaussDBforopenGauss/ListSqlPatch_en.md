# ListSqlPatch

This API is used to query all SQL patches.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/list-sql-patch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit
    required    integer    body    **Definition**:
    Number of records to query.
    **Constraints**:
    It cannot be a negative number.
    **Range**:
    The minimum value is 1 and the maximum value is 1000.
    **Default Value**:
    20
  --offset
    required    integer    body    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    N/A
    **Range**:
    An integer greater than or equal to 0.
    **Default Value**:
    0
  --instance_id
    optional    string    body    **Definition**:
    Instance ID, which must be the same as the path parameter instance_id.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --query_info.abort_patch
    optional    boolean    body    **Definition**:
    Patch type.
    **Range**:
    - true: Abort patch
    - false: Non-abort patch
  --query_info.enabled
    optional    boolean    body    **Definition**:
    Whether the patch takes effect.
    **Range**:
    - true: The patch takes effect.
    - false: The patch does not take effect.
  --query_info.node_id
    optional    string    body    **Definition**:
    Node ID.
    **Range**:
    N/A
  --query_info.patch_name
    optional    string    body    **Definition**:
    SQL patch name.
    **Range**:
    N/A
  --query_info.sql_id
    optional    string    body    **Definition**:
    Unique SQL ID.
    **Range**:
    N/A
  --query_info.sql_text
    optional    string    body    **Definition**:
    SQL text.
    **Range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListSqlPatch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSqlPatch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_id": "cc6fd964d93f4003851dfc29d57d30a5in14",
    "limit": 20,
    "offset": 0,
    "query_info": {
      "abort_patch": false,
      "enabled": false,
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch1",
      "sql_id": "2323132323",
      "sql_text": "select pg_sleep(5);"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListSqlPatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_patch_infos.[N].patch_name
    string    **Definition**:
    Patch name.
    **Range**:
    N/A
  sql_patch_infos.[N].sql_id
    string    **Definition**:
    Unique SQL ID that identifies the SQL text.
    **Range**:
    N/A
  sql_patch_infos.[N].enabled
    boolean    **Definition**:
    Whether the patch takes effect.
    **Range**:
    - true: The patch takes effect.
    - false: The patch does not take effect.
  sql_patch_infos.[N].patch_status
    string    **Definition**:
    Patch status. d indicates the SQL ID mode, and h indicates the SQL hash mode.
    **Range**:
    - d: SQL ID mode
    - h: SQL hash mode
  sql_patch_infos.[N].abort_patch
    boolean    **Definition**:
    Whether the patch is an abort patch.
    **Range**:
    - true: Yes
    - false: No
  sql_patch_infos.[N].hint
    string    **Definition**:
    Patch content (hint text).
    **Range**:
    N/A
  sql_patch_infos.[N].sql_text
    string    **Definition**:
    SQL text.
    **Range**:
    N/A
  sql_patch_infos.[N].node_id
    string    **Definition**:
    Node to which the SQL patch belongs. The primary DN for primary/standby instances and the CN for distributed instances.
    **Range**:
    N/A
  total
    integer    **Definition**:
    Number of SQL patches returned.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql_patch_infos": [
    {
      "abort_patch": false,
      "enabled": true,
      "hint": "indexscan(t1)",
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch_1",
      "patch_status": "d",
      "sql_id": "2311517824",
      "sql_text": "select pg_sleep(5);"
    },
    {
      "abort_patch": true,
      "enabled": true,
      "hint": "",
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch_2",
      "patch_status": "d",
      "sql_id": "2311517825",
      "sql_text": "select pg_sleep(7);"
    },
    {
      "abort_patch": true,
      "enabled": true,
      "hint": "",
      "node_id": "96e50db109374a3991e3af7b81cd328fno14",
      "patch_name": "patch_3",
      "patch_status": "h",
      "sql_id": "2311517826",
      "sql_text": "select pg_sleep(7);"
    }
  ],
  "total": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.2xxxxx",
  "error_msg": "Cannot accept sql patches with duplicate unique sql id."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
