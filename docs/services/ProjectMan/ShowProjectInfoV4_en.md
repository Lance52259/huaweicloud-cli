# ShowProjectInfoV4

Obtaining Project Details

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ProjectMan ShowProjectInfoV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project.project_num_id
    integer    Project numId
  project.project_id
    string    Project UUID.
  project.name
    string    Project
  project.created_on
    integer    Indicates the time when the project is created.
  project.updated_on
    integer    Indicates the time when the project is updated.
  project.project_type
    string    Project Type
  project.archive
    integer    Archived or Not
  project.enterprise_id
    string    Enterprise project ID.
  project.project_code
    string    Project Code
  project.creator.user_num_id
    integer    Creator num_id
  project.creator.user_id
    string    UUID of the creator.
  project.creator.user_name
    string    Creator name
  project.creator.domain_id
    string    Creator tenant ID.
  project.creator.domain_name
    string    Tenant name of the creator.
  project.creator.nick_name
    string    Indicates the nickname of the creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project": {
    "archive": 1,
    "created_on": 1576114296000,
    "creator": {
      "domain_id": "2489d8cbba804db8bcd35384685ff3ac",
      "domain_name": "devcloud_mobile_wwx630014_01",
      "nick_name": "Tom.M.Riddle",
      "user_id": "c4bd39f0573a436589714bedbcca8536",
      "user_name": "devcloud_mobile_wwx630014_01",
      "user_num_id": 4097
    },
    "enterprise_id": "041bd3eab86544863b8f92ffcd35e218",
    "name": "aaa",
    "project_code": "abc_123",
    "project_id": "41bd3eab86544863b8fc92ffcd35e3c8",
    "project_num_id": 3183801,
    "project_type": "scrum",
    "updated_on": 1576114296000
  }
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
