# ModifyParameterConfigTemplate

Modifying the parameter template based on the parameter template ID.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/configurations/{{config_id}}`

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
    required    string    path    Parameter Template ID.
  --values.{*}
    required    string    body    Parameter value object Map<String, String>, which contains user-defined parameter values based on the default parameter template.
  --description
    optional    string    body    Parameter Group Template Description.
```

## Examples

1. Run `hcloud GaussDBforopenGauss ModifyParameterConfigTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ModifyParameterConfigTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ModifyParameterConfigTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Tsk ID.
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
  "description": "paramTemplate-a867",
  "engine_version": "2.3",
  "id": "3ca44134a16d4bbab8eb701e025b19f7pr14",
  "instance_mode": "independent",
  "name": "paramTemplate-a867",
  "updated_at": "2022-08-05T08:15:07+0800"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
