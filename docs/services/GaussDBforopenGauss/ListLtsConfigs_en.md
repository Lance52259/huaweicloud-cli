# ListLtsConfigs

This API is used to view LTS log configurations.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/logs/lts-config`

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
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. This parameter is suitable only for enterprise tenants.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --instance_mode
    optional    string    query    **Definition**:
    Instance type.
    **Constraints**:
    N/A
    **Range**:
    - Ha: centralized type.
    - Independent: independent deployment.
    - Combined: combined deployment.
    
    **Default Value**:
    N/A
  --instance_name
    optional    string    query    **Definition**:
    Instance name.
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1, 50]
    **Default Value**:
    50
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0, 2^31-1]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListLtsConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListLtsConfigs --skeleton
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
    "instance_mode": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListLtsConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of records.
    **Range**:
    N/A
  instance_lts_configs.[N].instance
    object    **Definition**:
    Basic instance information.
  instance_lts_configs.[N].lts_configs.[N].log_type
    string    **Definition**:
    Log type.
    **Range**:
    - audit_log：audit log.
  instance_lts_configs.[N].lts_configs.[N].lts_group_id
    string    **Definition**:
    ID of the LTS log group. If enabled is set to false, this parameter indicates the ID of the latest associated LTS log group.
    **Range**:
    N/A
  instance_lts_configs.[N].lts_configs.[N].lts_stream_id
    string    **Definition**:
    ID of the LTS log stream. If enabled is set to false, this parameter indicates the ID of the latest associated LTS log stream.
    **Range**:
    N/A
  instance_lts_configs.[N].lts_configs.[N].enabled
    boolean    **Definition**:
    Whether the configuration is enabled.
    **Range**:
    - true：enabled.
    - false：disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_lts_configs": [
    {
      "instance": {
        "actions": [],
        "datastore": {
          "type": "gauss-13c7",
          "version": ""
        },
        "enterprise_project_id": "0",
        "frozen_flag": 0,
        "id": "889e005a27254666813a78dba117c0b2in14",
        "mode": "Ha",
        "name": "gauss-13c7",
        "status": "normal"
      },
      "lts_configs": []
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
