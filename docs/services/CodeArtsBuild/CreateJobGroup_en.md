# CreateJobGroup

This API is used to create a build task group.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v1/job/{{project_id}}/group/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    optional    string    body    Task group ID.
  --id
    optional    string    body    Primary key ID.
  --name
    optional    string    body    Group name.
  --parent_id
    optional    string    body    Parent group ID.
  --project_id
    optional    string    body    CodeArts project ID. For details about how to obtain the CodeArts project ID, see [Obtaining a CodeArts Project ID](https://support.huaweicloud.com/api-codeci/cloudbuild_03_0022.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild CreateJobGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild CreateJobGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "61cd2b1179a74c54853ca1da822dfe21",
    "id": "66936fb8ea74472dbe7b05a46a50e62c",
    "name": "Test grouping",
    "parent_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
    "project_id": "923785f9674548259144259077bc6a98"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild CreateJobGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].id
    string    Primary key ID.
  result.[N].name
    string    Group name.
  result.[N].project_id
    string    CodeArts project ID. ID of the project to which the build task belongs.
  result.[N].parent_id
    string    Parent group ID.
  result.[N].group_id
    string    Task group ID.
  result.[N].domain_id
    string    Tenant ID.
  result.[N].ordinal
    string    Group index.
  result.[N].create_user
    string    Creator.
  result.[N].update_user
    string    Modifier (the user who performs modification).
  result.[N].create_time
    string    Creation time.
  result.[N].update_time
    string    Modification time.
  result.[N].path_id
    string    Group address ID.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": [
    {
      "create_time": "2025-06-05T07:31:13+0800",
      "create_user": "test1",
      "domain_id": "60021bab32fd450aa2cb89226f425e06",
      "id": "70e158b6054e442893d7f5a79d34ce61",
      "name": "group-test-777",
      "ordinal": 2,
      "parent_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
      "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17.66936fb8ea74472dbe7b05a46a50e62c",
      "project_id": "923785f9674548259144259077bc6a98",
      "update_time": "2025-06-09T09:40:58+0800",
      "update_user": "test1"
    }
  ],
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
