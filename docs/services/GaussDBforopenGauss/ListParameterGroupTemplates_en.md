# ListParameterGroupTemplates

This API is used to obtain parameter templates, including all databases' default and custom parameter templates.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.2/{{project_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --limit
    optional    integer    query    **Definition**:
    Number of records to be queried. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1, 100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0,2147483647]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

```bash
hcloud GaussDBforopenGauss ListParameterGroupTemplates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**:
    Number of wait events.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
  configurations.[N].id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configurations.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configurations.[N].description
    string    **Definition**:
    Enterprise project description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configurations.[N].datastore_version
    string    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configurations.[N].datastore_name
    string    **Definition**:
    Engine name.
    **Constraints**:
    N/A
    **Range**:
    GaussDB
    **Default Value**:
    N/A
  configurations.[N].node_type
    string    **Definition**:
    Node type.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configurations.[N].ha_mode
    string    **Definition**:
    Instance type.
    **Constraints**:
    N/A
    **Range**:
    The value is case-sensitive. The value Enterprise indicates a distributed instance (Enterprise Edition). The value centralization_standard indicates a centralized instance.
    **Default Value**:
    N/A
  configurations.[N].created
    string    **Definition**:
    Creation time in the yyyy-mm-dd hh:mm:ss timezone format.  timezone indicates the time zone.  When the instance is being created, the value is the time when the creation request is delivered. After the instance is created, the value is the time when the creation is complete. for example, 2024-07-02 08:32:07 UTC.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configurations.[N].updated
    string    **Definition**:
    Update time. The format is the same as that of the created field.  The value is empty when the instance is being created. After the instance is created, the value is not empty.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configurations.[N].user_defined
    boolean    **Definition**:
    Whether the parameter template is a custom template.
    **Constraints**:
    N/A
    **Range**:
    false: The parameter template is a default template.  true: The parameter template is a custom template.
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "GaussDB",
      "datastore_version": "V2.0-2.0",
      "description": "Default parameter template for Enterprise Edition GaussDB V2.0-2.0-Independent",
      "ha_mode": "enterprise",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr14",
      "name": "Default-Enterprise-Edition-GaussDB-V2.0-2.0-INDEP",
      "node_type": "independent",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
