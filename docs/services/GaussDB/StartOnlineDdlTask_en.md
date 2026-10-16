# StartOnlineDdlTask

This API is used to enable a lock-free change task for an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/online-ddl-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **en-us**: English
    - **zh-cn**: Chinese
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    
    **Default Value**
    
    N/A
  --task_content.[N].ddl_info.[N].sql
    required    string    body    **Definition**
    
    SQL statement for a lock-free change.
    
    **Constraints**
    
    The value must comply with the ALTER TABLE statement syntax. Separate multiple SQL statements with semicolons (;).
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --task_content.[N].schema
    required    string    body    **Definition**
    
    Target database of a lock-free change.
    To obtain this value, see [Querying Databases](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlDatabase.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --auto_clear
    optional    boolean    body    **Definition**
    
    Whether to enable automatic temporary table cleanup.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **true**: Automatic temporary table cleanup is enabled.
    - **false**: Automatic temporary table cleanup is disabled.
    
    **Default Value**
    
    false
```

## Examples

1. Run `hcloud GaussDB StartOnlineDdlTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB StartOnlineDdlTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto_clear": true,
    "task_content": [
      {
        "ddl_info": [
          {
            "sql": "value"
          }
        ],
        "schema": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB StartOnlineDdlTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    
    ID of the workflow for enabling a lock-free change task of an instance.
    
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "42371a73-a6ec-43e4-89d6-540f492f7e7b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
