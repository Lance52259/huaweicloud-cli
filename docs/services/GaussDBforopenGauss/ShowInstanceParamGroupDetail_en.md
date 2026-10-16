# ShowInstanceParamGroupDetail

This API is used to obtain parameters of a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.2/{{project_id}}/instances/{{instance_id}}/configurations`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowInstanceParamGroupDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastore_version
    string    **Definition**
    Engine version.
    **Range**
    N/A
  datastore_name
    string    **Definition**
    Engine name.
    **Range**
    N/A
  created
    string    **Definition**
    Creation time in the yyyy-MM-dd HH:mm:ss format.
    **Range**
    N/A
  updated
    string    **Definition**
    Update time in the yyyy-MM-ddHH:mm:ss format.
    **Range**
    N/A
  configuration_parameters.[N].name
    string    **Definition**
    Parameter name.
    **Range**
    N/A
  configuration_parameters.[N].value
    string    **Definition**
    Parameter value.
    **Range**
    N/A
  configuration_parameters.[N].restart_required
    boolean    **Definition**
    Whether a reboot is required after the parameter is modified.
    **Range**
    N/A
  configuration_parameters.[N].readonly
    boolean    **Definition**
    Whether the value of the parameter is read-only and cannot be changed.
    **Range**
    - true: The value of the parameter is read-only and cannot be changed.
    - false: The value can be changed.
  configuration_parameters.[N].value_range
    string    **Definition**
    Parameter value range.
    **Range**
    N/A
  configuration_parameters.[N].type
    string    **Definition**
    Parameter type.
    **Range**
    - string: character string
    - integer: integer
    - boolean: boolean value
    - list: list of objects
    - float: floating-point number
  configuration_parameters.[N].description
    string    Parameter description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_parameters": [
    {
      "description": "Determines whether to audit the CREATE, DROP, and ALTER operations on GaussDB Kernel database objects. GaussDB Kernel database objects include databases, users, schemas, and tables. You can change the parameter value to audit only the operations on required database objects. During a forcible primary/standby failover, set audit_system_object to the maximum value and audit all DDL objects. If the parameter value is incorrectly changed, DDL audit logs will be lost. Contact customer service personnel to change it.",
      "name": "audit_system_object",
      "readonly": true,
      "restart_required": false,
      "type": "integer",
      "value": 12295,
      "value_range": "0-2097151"
    }
  ],
  "created": "2018-10-11 11:40:44",
  "datastore_name": "GaussDB",
  "datastore_version": "V2.0-1.4",
  "updated": "2018-10-11 11:40:44"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
