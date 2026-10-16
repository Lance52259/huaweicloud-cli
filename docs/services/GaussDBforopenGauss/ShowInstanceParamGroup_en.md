# ShowInstanceParamGroup

This API is used to obtain parameters of a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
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
hcloud GaussDBforopenGauss ShowInstanceParamGroup --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastore_version
    string    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  datastore_name
    string    **Definition**:
    Engine name.
    **Constraints**:
    N/A
    **Range**:
    GaussDB
    **Default Value**:
    N/A
  created
    string    **Definition**:
    Creation time in the yyyy-mm-dd hh:mm:ss timezone format.  timezone indicates the time zone.  When the instance is being created, the value is the time when the creation request is delivered. After the instance is created, the value is the time when the creation is complete. for example, 2024-07-02 08:32:07 UTC.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  updated
    string    **Definition**:
    Update time. The format is the same as that of the created field.  The value is empty when the instance is being created. After the instance is created, the value is not empty.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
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
      "description": "Example",
      "name": "cn:enable_tsdb",
      "restart_required": false,
      "type": "integer",
      "value": "on",
      "value_range": "on,off"
    }
  ],
  "created": "2018-10-11 11:40:44",
  "datastore_name": "GaussDB",
  "datastore_version": "1.4",
  "updated": "2018-10-11 11:40:44"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
