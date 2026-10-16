# ListGroupTree

This API is used to query a group tree.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/{{project_id}}/group/tree`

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
hcloud CodeArtsBuild ListGroupTree --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].id
    string    Group ID.
  result.[N].domain_id
    string    Tenant ID.
  result.[N].project_id
    string    CodeArts project ID. ID of the project to which the build task belongs.
  result.[N].name
    string    Group name.
  result.[N].parent_id
    string    Parent group ID.
  result.[N].path_id
    string    Group path.
  result.[N].ordinal
    integer    Ordinal.
  result.[N].create_user
    string    User who creates the group.
  result.[N].update_user
    string    User who updates the group.
  result.[N].create_time
    string    Creation time.
  result.[N].update_time
    string    Update time.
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
      "children": [
        {
          "children": null,
          "create_time": "2025-06-10T09:50:28+0800",
          "create_user": "devcloud_codeci_z00485259_02",
          "domain_id": "60021bab32fd450aa2cb89226f425e06",
          "id": "e2c52ec7654948c09e635697a4ffcb59",
          "name": "GroupTest2225",
          "ordinal": 7,
          "parent_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
          "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17.e2c52ec7654948c09e635697a4ffcb59",
          "project_id": "923785f9674548259144259077bc6a98",
          "update_time": null,
          "update_user": null
        },
        {
          "children": null,
          "create_time": "2025-06-09T02:55:39+0800",
          "create_user": "devcloud_codeci_z00485259_02",
          "domain_id": "60021bab32fd450aa2cb89226f425e06",
          "id": "70e158b6054e442893d7f5a79d34ce61",
          "name": "NewGroup237",
          "ordinal": 6,
          "parent_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
          "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17.70e158b6054e442893d7f5a79d34ce61",
          "project_id": "923785f9674548259144259077bc6a98",
          "update_time": "2025-06-09T02:58:36+0800",
          "update_user": "devcloud_codeci_z00485259_02"
        }
      ],
      "create_time": "2025-06-05T07:06:50+0800",
      "create_user": "devcloud_codeci_z00485259_02",
      "domain_id": "60021bab32fd450aa2cb89226f425e06",
      "id": "b13c933bbc6f4d09a98ef09e4cc07e17",
      "name": "create_a_new_group-2160794",
      "ordinal": 0,
      "parent_id": null,
      "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
      "project_id": "923785f9674548259144259077bc6a98",
      "update_time": null,
      "update_user": null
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
