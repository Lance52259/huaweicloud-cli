# ShowAllFaceSets

This API is used to query the statuses of all facial image libraries of the current user.

- Service: FRS (FRS)
- API Version: v2
- Request: `GET 01 /v2/{{project_id}}/face-sets`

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
```

## Examples

```bash
hcloud FRS ShowAllFaceSets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  face_sets_info.[N].face_number
    integer    Number of faces in a facial image library
  face_sets_info.[N].external_fields
    object    Additional field a user customizes
  face_sets_info.[N].face_set_id
    string    ID of a facial image library. It is a randomly generated string containing eight characters.
  face_sets_info.[N].face_set_name
    string    Name of a facial image library.
  face_sets_info.[N].create_date
    string    Creation time.
  face_sets_info.[N].face_set_capacity
    integer    Maximum capacity of a facial image library
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "face_sets_info": [
    {
      "create_date": "2019-09-11 07:43:48",
      "external_fields": {
        "id": {
          "type": "string"
        },
        "number": {
          "type": "integer"
        },
        "timestamp": {
          "type": "long"
        }
      },
      "face_number": 100,
      "face_set_capacity": 100000,
      "face_set_id": "TQRd8QI9",
      "face_set_name": "AI_test"
    },
    {
      "create_date": "2019-10-21 07:50:19",
      "external_fields": {
        "boolean_filter": {
          "type": "boolean"
        },
        "double_filter": {
          "type": "double"
        },
        "float_filter": {
          "type": "float"
        },
        "int_filter": {
          "type": "integer"
        },
        "long_filter": {
          "type": "long"
        },
        "string_filter": {
          "type": "string"
        }
      },
      "face_number": 9,
      "face_set_capacity": 100000,
      "face_set_id": "IkluYzS3",
      "face_set_name": "face1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FRS.0202",
  "error_msg": "The service has been freeze."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
