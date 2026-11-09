# ListDdmConfigurations

Obtain parameter templates, including all default and custom parameter templates.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 10.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListDdmConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configurations.[N].created
    string    Creation time. The format is yyyy-MM-ddTHH:mm:ssZ.
    
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
  configurations.[N].datastore_name
    string    Database type.
  configurations.[N].description
    string    Parameter template description.
  configurations.[N].id
    string    Parameter template ID.
  configurations.[N].name
    string    Parameter template name.
  configurations.[N].updated
    string    Update time. The format is yyyy-MM-ddTHH:mm:ssZ.
    
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
  configurations.[N].user_defined
    boolean    Whether the parameter template is a custom template. The value can be:
    
    false: The parameter template is a default template.
    
    true: The parameter template is a custom template.
  limit
    integer    Number of records displayed on each page.
  offset
    integer    Which page the server starts returning items.
  total
    integer    Number of engine versions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "created": "2021-12-14T07:46:22+0000",
      "datastore_name": "ddm",
      "description": "",
      "id": "7cca90a045af42529540e9fccd409ce0pr09",
      "name": "ddm-param1724812450",
      "updated": "2021-12-14T07:46:22+0000",
      "user_defined": false
    }
  ],
  "limit": 10,
  "offset": 0,
  "total": 59
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
