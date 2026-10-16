# GetDocumentAtomicInfo

Obtains atomic capability details.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/atomics/{{atomic_unique_key}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --atomic_unique_key
    required    string    path    -
```

## Examples

```bash
hcloud COC GetDocumentAtomicInfo --cli-profile=profileName --atomic_unique_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
  data.atomic_unique_key
    string    Unique ID of an atomic capability,Only letters and underscores (_) are allowed and start with a letter
  data.atomic_name_zh
    string    Chinese name
  data.atomic_name_en
    string    English name
  data.tags.[N]
    array<string>    Label Information
  data.inputs.[N].param_key
    string    Parameter variable name, which is referenced in the atomic capability during execution
  data.inputs.[N].param_name_zh
    string    Chinese name of the parameter, which is used when the drop-down list box is displayed
  data.inputs.[N].param_name_en
    string    English name of the parameter, which is used when the drop-down list box is displayed
  data.inputs.[N].required
    boolean    Mandatory or Not
  data.inputs.[N].param_type
    string    Parameter type: constant/dictionary
  data.inputs.[N].min
    integer    Min
  data.inputs.[N].max
    integer    Max
  data.inputs.[N].min_len
    integer    Minimum length
  data.inputs.[N].max_len
    integer    Maximum length
  data.inputs.[N].pattern
    string    regular limit expression
  data.outputs.supported
    boolean    -
  data.outputs.type
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "atomic_name_en": "Execute script",
    "atomic_name_zh": "Execute a custom script.",
    "atomic_unique_key": "custom_script_execute",
    "display_region": "REQUIRED",
    "inputs": [
      {
        "default_value": "0",
        "max": 1200,
        "max_len": null,
        "min": 0,
        "min_len": null,
        "param_enums": null,
        "param_key": "wait_uniagent_time",
        "param_name_en": "Maximum Waiting Time for UniAgent Startup (second)",
        "param_name_zh": "Maximum waiting time for UniAgent startup (s)",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": false,
        "type": "integer"
      },
      {
        "default_value": null,
        "max": null,
        "max_len": null,
        "min": null,
        "min_len": null,
        "param_enums": null,
        "param_key": "script_uuid",
        "param_name_en": "Script uuid",
        "param_name_zh": "Script UUID",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": true,
        "type": null
      },
      {
        "default_value": null,
        "max": null,
        "max_len": 32,
        "min": null,
        "min_len": null,
        "param_enums": null,
        "param_key": "execute_user",
        "param_name_en": "Script execute os user",
        "param_name_zh": "Script execution user",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": true,
        "type": "string"
      },
      {
        "default_value": "60",
        "max": 1800,
        "max_len": null,
        "min": 6,
        "min_len": null,
        "param_enums": null,
        "param_key": "timeout",
        "param_name_en": "Script execute timeout (second)",
        "param_name_zh": "Script execution timeout (s)",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": true,
        "type": "integer"
      },
      {
        "default_value": "100",
        "max": 100,
        "max_len": null,
        "min": 0,
        "min_len": null,
        "param_enums": null,
        "param_key": "success_rate",
        "param_name_en": "Success rate (%)",
        "param_name_zh": "Success rate threshold (%)",
        "param_type": "CONSTANT",
        "pattern": null,
        "required": false,
        "type": "integer"
      },
      {
        "default_value": null,
        "max": null,
        "max_len": null,
        "min": null,
        "min_len": null,
        "param_enums": null,
        "param_key": "script_params",
        "param_name_en": "Script execute inputs",
        "param_name_zh": "Script input parameters",
        "param_type": "DICTIONARY",
        "pattern": null,
        "required": false,
        "type": null
      }
    ],
    "outputs": {
      "supported": false,
      "type": null
    },
    "tags": [
      "CUSTOM"
    ],
    "target_instance": {
      "limit": null,
      "required": true
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
