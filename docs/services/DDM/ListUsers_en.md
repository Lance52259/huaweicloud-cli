# ListUsers

This API is used to query DDM accounts.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 128.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListUsers --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_no
    integer    Current page.
  page_size
    integer    Data records on the current page.
  total_page
    integer    Total number of pages.
  total_record
    integer    Total number of records.
  users.[N].base_authority.[N]
    array<string>    Basic permissions of the DDM account.
    
    The value can be CREATE, DROP, ALTER, INDEX, INSERT, DELETE, UPDATE, and SELECT.
  users.[N].created
    integer    Time when the DDM account is created in the UNIX timestamp format.
  users.[N].databases.[N].description
    string    Schema description.
  users.[N].databases.[N].name
    string    Name of the schema associated with the DDM account.
  users.[N].description
    string    Description of the DDM account.
  users.[N].extend_authority.[N]
    array<string>    Extended permissions of the DDM account. This parameter is unavailable since August 2021 and was deleted in September 2021.
    
    The value can be fulltableDelete, fulltableSelect, or fulltableUpdate.
  users.[N].name
    string    Username of the DDM account.
  users.[N].password_last_changed
    integer    Time when the DDM account is modified in the UNIX timestamp format.
  users.[N].status
    string    Status of the DDM account.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_no": 1,
  "page_size": 10,
  "total_page": 1,
  "total_record": 1,
  "users": [
    {
      "base_authority": [
        "SELECT"
      ],
      "created": 1624929238939,
      "databases": [
        {
          "description": "Schema",
          "name": "zhxtest"
        }
      ],
      "description": "Account",
      "name": "ddmtest",
      "password_last_changed": 1624929238939,
      "status": "RUNNING"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
