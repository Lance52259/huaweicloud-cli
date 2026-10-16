# ListDomainNotAddedProjectsV4

Obtaining Projects That an Account Has Not Joined

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/domain/not-added`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    optional    integer    query    Specifies the paging index and offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
```

## Examples

```bash
hcloud ProjectMan ListDomainNotAddedProjectsV4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  projects.[N].project_num_id
    integer    Project ID
  projects.[N].project_id
    string    Project ID
  projects.[N].project_name
    string    Project name
  projects.[N].description
    string    Description
  projects.[N].created_time
    integer    Indicates the time when the project is created.
  projects.[N].updated_time
    integer    Indicates the time when the project is updated.
  projects.[N].project_type
    string    Project Type
  projects.[N].creator.user_num_id
    integer    Creator numId
  projects.[N].creator.user_id
    string    Creator ID
  projects.[N].creator.user_name
    string    Creator name
  projects.[N].creator.domain_id
    string    Creator tenant ID.
  projects.[N].creator.domain_name
    string    Tenant name of the creator.
  projects.[N].creator.nick_name
    string    Tenant nickname of the creator.
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "created_time": "1571296951000",
      "creator": {
        "domain_id": "2489d8cbba804db8bcd35384685ff3ac",
        "domain_name": "devcloud_mobile_wwx630014_01",
        "nick_name": "Tom.M.Riddle",
        "user_id": "c4bd39f0573a436589714bedbcca8536",
        "user_name": "devcloud_mobile_wwx630014_01",
        "user_num_id": 4097
      },
      "description": "This is a demo.",
      "project_id": "e2da96a5d2c845e284f0ad47f8ca8cb1",
      "project_name": "dsadasdsasss",
      "project_num_id": 3056544,
      "project_type": "scrum",
      "updated_time": "1571296951000"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
