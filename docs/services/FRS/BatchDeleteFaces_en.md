# BatchDeleteFaces

This API is used to batch delete multiple faces that meet specified criteria you customize.

- Service: FRS (FRS)
- API Version: v2
- Request: `DELETE 01 /v2/{{project_id}}/face-sets/{{face_set_name}}/faces/batch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The FRS can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS). Currently, only the pay-per-use billing mode is supported.
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-2#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Description:
    After an enterprise project is created, parameters are transferred in the following scenarios:
    
    - If a correct enterprise project ID is carried and the FRS service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the FRS service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the FRS service can still be used properly, the bills will be categorized under the default enterprise project.
  --face_set_name
    required    string    path    Name of a facial image library.
  --filter
    required    string    body    Filter criteria. For details, see [filter syntax](https://support.huaweicloud.com/intl/en-us/api-face/face_02_0014.html).
```

## Examples

```bash
hcloud FRS BatchDeleteFaces --cli-profile=profileName --project_id=value --face_set_name=value --filter=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  face_number
    integer    Number of deleted faces. This parameter is empty when the API call fails
  face_set_id
    string    ID of a facial image library. This parameter is empty when the API call fails
  face_set_name
    string    Name of a facial image library. This parameter is empty when the API call fails
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "face_number": 1,
  "face_set_id": "T785tx1N",
  "face_set_name": "showFaceSet"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FRS.0407",
  "error_msg": "All the data not suitable, no data to be deleted."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
