# ListConfigurations

This API is used to obtain parameter templates, including all of the default and custom parameter templates.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
```

## Examples

```bash
hcloud GaussDBforopenGauss ListConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    -
  configurations.[N].id
    string    Parameter template ID.
  configurations.[N].name
    string    Parameter template name.
  configurations.[N].description
    string    Parameter template description.
  configurations.[N].datastore_version
    string    Engine version.
  configurations.[N].datastore_name
    string    Engine name.
  configurations.[N].ha_mode
    string    Database deployment model.
  configurations.[N].created
    string    Creation time in the "yyyy-MM-dd HH:mm:ss" format.
  configurations.[N].updated
    string    Update time in the "yyyy-MM-dd HH:mm:ss" format.
  configurations.[N].user_defined
    boolean    Whether the parameter template is a custom template.
    
    **false**: default template.
    **true**: custom template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "GaussDB(for openGauss)",
      "datastore_version": "2.0",
      "description": "Default parameter template for Enterprise Edition GaussDB 2.0-Independent",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr01",
      "name": "Default-Enterprise-Edition-GaussDB-2.0-INDEP",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
