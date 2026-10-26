# ListProjectsV4

Querying Projects

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    The minimum value is 1 and the maximum value is 1000.
  --offset
    required    integer    query    The offset starts from 0.
  --archive
    optional    string    query    Indicates whether to archive. true: yes; false: no
  --project_type
    optional    string    query    Project Type scrum|xboard
  --query_type
    optional    string    query    By default, the list of projects that the current user participates in is returned. domain_projects indicates the list of all projects under the tenant. absent indicates the list of tenant projects that the current user does not participate in.
  --search
    optional    string    query    Fuzzy query of project names or descriptions. Advanced query such as wildcard characters is not supported.
  --sort
    optional    string    query    Sorting condition. By default, the creation time is sorted in descending order (name|created_on)(asc|desc).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ListProjectsV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ListProjectsV4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "archive": "value",
    "limit": 1,
    "offset": 1,
    "project_type": "value",
    "query_type": "value",
    "search": "value",
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ListProjectsV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  projects.[N].project_num_id
    integer    Project numId
  projects.[N].project_id
    string    Project UUID.
  projects.[N].project_name
    string    Project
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
    integer    Number of projects
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "created_time": 1576114296000,
      "creator": {
        "domain_id": "2489d8cbba804db8bcd35384685ff3ac",
        "domain_name": "devcloud_mobile_wwx630014_01",
        "nick_name": "Tom.M.Riddle",
        "user_id": "c4bd39f0573a436589714bedbcca8536",
        "user_name": "devcloud_mobile_wwx630014_01",
        "user_num_id": 4097
      },
      "description": "This is a demo.",
      "project_id": "41bd3eab86544863b8fc92ffcd35e3c8",
      "project_name": "aaa",
      "project_num_id": 3183801,
      "project_type": "xboard",
      "updated_time": 1576114296000
    }
  ],
  "total": 10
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
### Error response example (HTTP 403)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
