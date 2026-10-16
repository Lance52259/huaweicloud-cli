# ShowOutputInfo

Obtaining Build Product Details

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/jobs/{{job_id}}/{{build_no}}/output-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --build_no
    required    integer    path    build task build ID, which starts from 1 and increases by 1 for each build.
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
```

## Examples

```bash
hcloud CodeArtsBuild ShowOutputInfo --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    status
  error
    object    error
  result.package_info.project_id
    string    ID of the project to which the build task belongs.
  result.package_info.name
    string    Product Name
  result.package_info.version
    string    Product Version
  result.package_info.package_type
    string    Product Type
  result.package_info.uri
    string    Product Path
  result.package_info.type
    string    Type
  result.package_info.daily_build_number
    string    Build ID, starting from 1 every day.
  result.package_infos.{*}.project_id
    string    ID of the project to which the build task belongs.
  result.package_infos.{*}.name
    string    Product Name
  result.package_infos.{*}.version
    string    Product Version
  result.package_infos.{*}.package_type
    string    Product Type
  result.package_infos.{*}.uri
    string    Product Path
  result.package_infos.{*}.type
    string    Type
  result.package_infos.{*}.daily_build_number
    string    Build ID, starting from 1 every day.
  result.image_infos.{*}.project_id
    string    ID of the project to which the build task belongs.
  result.image_infos.{*}.name
    string    Product Name
  result.image_infos.{*}.version
    string    Product Version
  result.image_infos.{*}.package_type
    string    Product Type
  result.image_infos.{*}.uri
    string    Product Path
  result.image_infos.{*}.type
    string    Type
  result.image_infos.{*}.daily_build_number
    string    Build ID, starting from 1 every day.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "image_infos": null,
    "package_info": null,
    "package_infos": {
      "additionalProp1": {
        "daily_build_number": "a287e712be6c404ca26e5f69040fa12b",
        "name": "a287e712be6c404ca26e5f69040fa12b",
        "package_type": "a287e712be6c404ca26e5f69040fa12b",
        "project_id": "a287e712be6c404ca26e5f69040fa12b",
        "type": "a287e712be6c404ca26e5f69040fa12b",
        "uri": "a287e712be6c404ca26e5f69040fa12b",
        "version": "a287e712be6c404ca26e5f69040fa12b"
      }
    }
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
