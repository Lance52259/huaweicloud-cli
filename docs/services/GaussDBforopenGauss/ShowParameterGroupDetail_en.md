# ShowParameterGroupDetail

This API is used to query details about a parameter template based on the parameter template ID.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/configurations/{{config_id}}`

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
  --config_id
    required    string    path    **Definition**:
    Parameter template ID.  Obtain the parameter template ID by referring to [Obtaining Parameter Templates](#EN-US_TOPIC_0000001977546618).
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowParameterGroupDetail --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  description
    string    **Definition**:
    Enterprise project description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  engine_version
    string    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance_mode
    string    **Definition**:
    Instance mode.
    **Constraints**:
    N/A
    **Range**:
    basic: basic edition  enterprise: enterprise edition
    **Default Value**:
    N/A
  created_at
    string    **Definition**:
    Creation time, in UTC format. For example, 2018-05-18T06:49:06Z.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  updated_at
    string    **Definition**:
    Update time, in UTC format. For example, 2018-05-28T02:21:36Z.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configuration_parameters.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configuration_parameters.[N].value
    string    **Definition**:
    Tag value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configuration_parameters.[N].need_restart
    boolean    **Definition**:
    Whether a restart is required.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configuration_parameters.[N].readonly
    boolean    **Definition**:
    Database role permissions.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configuration_parameters.[N].value_range
    string    **Definition**:
    Parameter value range.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configuration_parameters.[N].data_type
    string    **Definition**:
    Parameter type. The value can be string, integer, boolean, list, or float.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  configuration_parameters.[N].description
    string    **Definition**:
    Enterprise project description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_parameters": [
    {
      "data_type": "integer",
      "description": "Determines whether to audit the CREATE, DROP, and ALTER operations on GaussDB Kernel database objects. GaussDB Kernel database objects include databases, users, schemas, and tables. You can change the parameter value to audit only the operations on required database objects. During a forcible primary/standby failover, set audit_system_object to the maximum value and audit all DDL objects. If the parameter value is incorrectly changed, DDL audit logs will be lost. Contact customer service personnel to change it.",
      "name": "audit_system_object",
      "need_restart": true,
      "readonly": true,
      "value": "12294",
      "value_range": "0-2097151"
    }
  ],
  "created_at": "2022-08-05T08:15:07+0800",
  "description": "Example",
  "engine_version": "V2.0-2.3",
  "id": "3ca44134a16d4bbab8eb701e025b19f7pr14",
  "instance_mode": "independent",
  "name": "paramTemplate-a867",
  "updated_at": "2022-08-05T08:15:07+0800"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
