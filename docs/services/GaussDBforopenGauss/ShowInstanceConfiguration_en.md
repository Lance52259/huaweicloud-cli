# ShowInstanceConfiguration

This API is used to obtain information about the parameter template of a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowInstanceConfiguration --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastore_version
    string    Engine version.
  datastore_name
    string    Engine name.
  created
    string    Creation time in the "yyyy-MM-dd HH:mm:ss" format.
  updated
    string    Update time in the "yyyy-MM-ddHH:mm:ss" format.
  configuration_parameters.[N].name
    string    Parameter name.
  configuration_parameters.[N].value
    string    Parameter value.
  configuration_parameters.[N].restart_required
    boolean    Whether a reboot is required after the parameter is modified.
  configuration_parameters.[N].value_range
    string    Parameter value range.
  configuration_parameters.[N].type
    string    Parameter type. The value can be **string**, **integer**, **boolean**, **list**, or **float**.
  configuration_parameters.[N].description
    string    Parameter description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_parameters": [
    {
      "description": "Whether to enable the time series database feature.",
      "name": "cn:enable_tsdb",
      "restart_required": false,
      "type": "integer",
      "value": "on",
      "value_range": "on,off"
    }
  ],
  "created": "2018-10-11 11:40:44",
  "datastore_name": "GaussDB(for openGauss)",
  "datastore_version": "1.4",
  "updated": "2018-10-11 11:40:44"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
