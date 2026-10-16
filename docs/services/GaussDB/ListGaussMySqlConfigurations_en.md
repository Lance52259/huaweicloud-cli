# ListGaussMySqlConfigurations

This API is used to obtain parameter templates, including all of the default and custom parameter templates.

- Service: GaussDB (GaussDB)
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
hcloud GaussDB ListGaussMySqlConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configurations.[N].id
    string    Parameter template ID.
  configurations.[N].name
    string    Parameter template name.
  configurations.[N].description
    string    Parameter template description.
  configurations.[N].datastore_version_name
    string    Engine version.
  configurations.[N].datastore_name
    string    Engine name.
  configurations.[N].created
    string    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format. 
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  configurations.[N].updated
    string    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format. 
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  configurations.[N].user_defined
    boolean    Whether the parameter template is a custom template.
    
    - **false**: default parameter template. 
    - **true**: custom template.
  total_count
    integer    Total number of parameter templates.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2019-05-15T11:53:34+0000",
      "datastore_name": "TaurusDB",
      "datastore_version_name": "8.0",
      "description": "configuration_test",
      "id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
      "name": "configuration_test",
      "updated": "2019-05-15T11:53:34+0000",
      "user_defined": true
    },
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "TaurusDB",
      "datastore_version_name": "8.0",
      "description": "Default parameter template for TaurusDB",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr07",
      "name": "Default-GaussDBforMySQL",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
