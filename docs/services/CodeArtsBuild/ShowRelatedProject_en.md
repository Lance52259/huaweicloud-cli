# ShowRelatedProject

Obtaining the Project Information List of the Current User

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/domain/project/related`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CodeArtsBuild ShowRelatedProject --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.total
    number    Total number of items.
  result.project_info_list.[N].identifier
    string    Unique ID.
  result.project_info_list.[N].name
    string    Project name.
  result.project_info_list.[N].author_id
    string    User ID.
  result.project_info_list.[N].is_creator
    boolean    Whether the user is the project creator.
  result.project_info_list.[N].author_domain_id
    string    Tenant ID of the project creator.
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
    "project_info_list": [
      {
        "author_domain_id": "60021bab32fd450aa2cb89226f425e06",
        "author_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "id": null,
        "identifier": "4c2acd331e214253a9e927c8beb48d67",
        "is_creator": true,
        "name": "/tfs//wxb//",
        "real_role": null,
        "status": null,
        "type": null,
        "watcher": null
      }
    ],
    "total": 1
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
