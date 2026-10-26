# UpdateMergeRequestTemplate

This API is used to update a merge request template.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/merge-requests/template/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --template_id
    required    integer    path    **Definition**
    MR template ID.
  --template_name
    required    string    body    **Definition**
    Template name.
  --auto_extract_mr_title
    optional    integer    body    **Definition**
    Auto extract MR title.
    0: not extract
    1: extract commit message
    2: extract the E2E ticket title
  --description
    optional    string    body    **Definition**
    Description.
  --is_default
    optional    boolean    body    **Definition**
    Whether to set as the default template.
  --is_wip
    optional    boolean    body    **Definition**
    Whether to add [WIP] to the title.
  --merge_request_title
    optional    string    body    **Definition**
    MR title. (This parameter is valid when the MR title is not auto extracted.)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateMergeRequestTemplate/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateMergeRequestTemplate/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_extract_mr_title": 1,
    "description": "value",
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "value",
    "template_name": "value"
  },
  "path": {
    "repository_id": 1,
    "template_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateMergeRequestTemplate/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_extract_mr_title": 0,
  "created_at": "2025-03-06T19:56:21+08:00",
  "creator": {
    "avatar_url": null,
    "email": "liujian@example.com",
    "id": 9124,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "dev",
    "state": "active",
    "tenant_name": "example_name",
    "username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
  },
  "description": "description",
  "from": null,
  "id": 2278,
  "is_default": true,
  "is_wip": true,
  "merge_request_title": "title",
  "repository_id": 2111987241,
  "template_name": "name",
  "updated_at": "2025-03-06T19:56:21+08:00"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
