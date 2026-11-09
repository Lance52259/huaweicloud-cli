# StartOnlineDdlTask

This API is used to enable a lock-free change task for an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/online-ddl-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB StartOnlineDdlTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB StartOnlineDdlTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_clear": true,
    "task_content": [
      {
        "ddl_info": [
          {
            "sql": "Alter table test_tb add name varchar(11)"
          }
        ],
        "schema": "testdb"
      }
    ]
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
hcloud GaussDB StartOnlineDdlTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
