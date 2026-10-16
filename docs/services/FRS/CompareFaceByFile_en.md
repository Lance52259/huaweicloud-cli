# CompareFaceByFile

This API is used to compare two faces to verify whether they belong to the same person and return the confidence level. If each input image contains multiple faces, the API selects the largest face for comparison.

- Service: FRS (FRS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/face-compare`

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
  --image1_file
    required    file    formData    Local image file, whose size cannot exceed 8 MB. The request format for uploading a file is multipart.
  --image2_file
    required    file    formData    Local image file, whose size cannot exceed 8 MB. The request format for uploading a file is multipart.
```

## Examples

1. Run `hcloud FRS CompareFaceByFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FRS CompareFaceByFile --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "image1_file": "path/to/file",
    "image2_file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud FRS CompareFaceByFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  image1_face.bounding_box.width
    integer    Width of a bounding box
  image1_face.bounding_box.top_left_y
    integer    Vertical coordinate of the upper-left corner of a bounding box
  image1_face.bounding_box.top_left_x
    integer    Horizontal coordinate of the upper-left corner of a bounding box
  image1_face.bounding_box.height
    integer    Height of a bounding box
  image2_face.bounding_box.width
    integer    Width of a bounding box
  image2_face.bounding_box.top_left_y
    integer    Vertical coordinate of the upper-left corner of a bounding box
  image2_face.bounding_box.top_left_x
    integer    Horizontal coordinate of the upper-left corner of a bounding box
  image2_face.bounding_box.height
    integer    Height of a bounding box
  similarity
    number    Face similarity. The value ranges from 0 to 1. A larger value indicates a higher similarity degree. Generally, if the value is greater than 0.93, the faces in two images belong to one person. This parameter is empty when the API call fails
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image1_face": {
    "bounding_box": {
      "height": 174,
      "top_left_x": 22,
      "top_left_y": 37,
      "width": 174
    }
  },
  "image2_face": {
    "bounding_box": {
      "height": 118,
      "top_left_x": 94,
      "top_left_y": 28,
      "width": 118
    }
  },
  "similarity": 0.4078676104545593
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FRS.0501",
  "error_msg": "Detect no face, check out your picture."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
