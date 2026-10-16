# ListEndPoints

This API is used to query the list of self-hosted repos.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/{{project_id}}/nexus`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of entries displayed on each page. The limit value is less than or equal to 100.
  --offset
    optional    integer    query    **Definition**: 
    The index of the page to start the query from.
    **Constraints**: 
    N/A.
    **Range**: 
    Use only numbers that are 0 or greater.
```

## Examples

```bash
hcloud CodeArtsBuild ListEndPoints --cli-profile=profileName --project_id=value --limit=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.endpoints.[N].authorization.parameters
    object    Parameters.
  result.endpoints.[N].authorization.scheme
    object    Scheme.
  result.endpoints.[N].uuid
    string    uuid
  result.endpoints.[N].url
    string    Access address (URL).
  result.endpoints.[N].name
    string    Name.
  result.endpoints.[N].project_uuid
    string    Project UUID.
  result.endpoints.[N].region_name
    string    Region name.
  result.endpoints.[N].data
    object    Data.
  result.endpoints.[N].module_id
    string    Module ID.
  result.endpoints.[N].created_by.username
    string    Creator username.
  result.endpoints.[N].created_by.user_id
    string    Creator user ID.
  result.total
    integer    **Definition**: 
    Volume of returned data.
    **Constraints**: 
    N/A.
    **Range**: 
    N/A.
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
  "result": {
    "endpoints": [
      {
        "authorization": {
          "parameters": null,
          "scheme": null
        },
        "created_by": {
          "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
          "username": "devcloud_codeci_z00485259_02"
        },
        "data": null,
        "module_id": "devcloud2018.codeci_endpoint_nexus.nexusEndpoint",
        "name": "test2",
        "project_uuid": "b4d3971c3988463b865f6f920846149e",
        "region_name": "cn-north-7",
        "url": "https://www.huaweicloud.com/",
        "uuid": "f411faccc648483a8cbb0efb63fc1b83"
      },
      {
        "authorization": {
          "parameters": null,
          "scheme": null
        },
        "created_by": {
          "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
          "username": "devcloud_codeci_z00485259_02"
        },
        "data": null,
        "module_id": "devcloud2018.codeci_endpoint_nexus.nexusEndpoint",
        "name": "test1",
        "project_uuid": "b4d3971c3988463b865f6f920846149e",
        "region_name": "cn-north-7",
        "url": "https://www.huaweicloud.com/",
        "uuid": "80101f3900f84b82855c81c4474c8969"
      }
    ],
    "total": 2
  },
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
