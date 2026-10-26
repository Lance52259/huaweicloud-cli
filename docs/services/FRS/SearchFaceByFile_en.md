# SearchFaceByFile

This API is used to search an existing facial image library for one or more faces similar to the input face, and return corresponding confidence levels. You can input an image or face ID to retrieve faces. If multiple facial images are input, the largest face detected in the images is used for retrieval.

- Service: FRS (FRS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/face-sets/{{face_set_name}}/search`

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
    required    string    path    Name of a facial image library.
  --image_file
    required    file    formData    Local image file, whose size cannot exceed 8 MB. It is recommended that the image size be less than 1 MB. The request format for uploading a file is multipart. This parameter is mandatory. The value can be image_url, image_base64, or face_id.
  --filter
    optional    string    formData    Filter criteria. For details, see [filter syntax](https://support.huaweicloud.com/intl/en-us/api-face/face_02_0014.html).
  --return_fields
    optional    string    formData    Custom fields to be returned
  --sort
    optional    string    formData    Field sorting is supported. For details, see [sorting syntax](https://support.huaweicloud.com/intl/en-us/api-face/face_02_0013.html).
  --threshold
    optional    number    formData    Face similarity threshold. If the similarity degree of a face is lower than the threshold, the face is not returned. The value ranges from 0 to 1. The recommended value is 0.93. The default value is 0.
  --top_n
    optional    integer    formData    N faces returned that are most similar to the input one. The default value of N is 10.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FRS SearchFaceByFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FRS SearchFaceByFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "filter": "value",
    "image_file": "path/to/file",
    "return_fields": "value",
    "sort": "value",
    "threshold": 1,
    "top_n": 1
  },
  "path": {
    "face_set_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FRS SearchFaceByFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  faces.[N].bounding_box.width
    integer    Width of a bounding box
  faces.[N].bounding_box.top_left_y
    integer    Vertical coordinate of the upper-left corner of a bounding box
  faces.[N].bounding_box.top_left_x
    integer    Horizontal coordinate of the upper-left corner of a bounding box
  faces.[N].bounding_box.height
    integer    Height of a bounding box
  faces.[N].similarity
    number    Similarity degree in Face Retrieval
  faces.[N].external_fields
    object    Additional field a user customizes
  faces.[N].external_image_id
    string    ID of the external image to which a face belongs
  faces.[N].face_id
    string    Face ID, the unique ID generated by the system
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "faces": [
    {
      "bounding_box": {
        "height": 170,
        "top_left_x": 20,
        "top_left_y": 37,
        "width": 170
      },
      "external_fields": {
        "id": "home",
        "timestamp": 12
      },
      "external_image_id": "123",
      "face_id": "6KLB1Ktu",
      "similarity": 0.996146
    },
    {
      "bounding_box": {
        "height": 170,
        "top_left_x": 20,
        "top_left_y": 37,
        "width": 170
      },
      "external_fields": {
        "id": "home1",
        "timestamp": 12
      },
      "external_image_id": "12",
      "face_id": "PexOpqRj",
      "similarity": 0.996146
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FRS.0021",
  "error_msg": "The URL is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
