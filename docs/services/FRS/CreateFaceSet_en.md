# CreateFaceSet

This API is used to create a facial image library for storing facial features. You can create a maximum of 10 facial image libraries. Each library contains a maximum of 100,000 facial features.

- Service: FRS (FRS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/face-sets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    required    string    body    Name of a facial image library. Do not start the name of a facial image library with an underscore (_). Otherwise, the Cloud Eye service cannot collect the number of faces.
  --external_fields.{*}.type
    optional    string    body    Data type. Available values are string, integer, double, and long.
  --face_set_capacity
    optional    integer    body    Maximum capacity of a facial image library. The value is an integer multiple of 10,000, for example, 30,000. The default value is 100000 and the maximum value is also 100000. You can create a new facial image library to expand the capacity. Each user can use 10 facial image libraries free of charge by default. Each library can house a maximum of 100,000 facial features.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FRS CreateFaceSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FRS CreateFaceSet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "external_fields": {
      "{*}": {
        "type": "string"
      }
    },
    "face_set_capacity": 0,
    "face_set_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FRS CreateFaceSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  face_set_info.face_number
    integer    Number of faces in a facial image library
  face_set_info.external_fields
    object    Additional field a user customizes
  face_set_info.face_set_id
    string    ID of a facial image library. It is a randomly generated string containing eight characters.
  face_set_info.face_set_name
    string    Name of a facial image library.
  face_set_info.create_date
    string    Creation time.
  face_set_info.face_set_capacity
    integer    Maximum capacity of a facial image library
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "face_set_info": {
    "create_date": "2018-05-28 02:19:00",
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
    "face_number": 0,
    "face_set_capacity": 10000,
    "face_set_id": "WYYOFIGb",
    "face_set_name": "test10"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FRS.0002",
  "error_msg": "The authentication token is abnormal."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
