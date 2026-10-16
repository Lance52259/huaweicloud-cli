# DetectFaceByUrlIntl

This API is used to detect, locate, and analyze the face in an input image, and output the key facial points and attributes.

- Service: FRS (FRS)
- API Version: v2
- Request: `POST 05 /v2/{{project_id}}/face-detect`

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
  --image_url
    required    string    body    Image URL. Currently, only the URL of an OBS bucket on HUAWEI CLOUD is supported and FRS must have the permission to read data in the OBS bucket. 
    For details about how to obtain the read permission, see [Service Authorization](https://support.huaweicloud.com/intl/en-us/api-face/face_02_0006.html).
  --attributes
    optional    string    body    Whether to return the facial attribute list. Multiple attributes are separated by commas (,). Currently, the following attributes are supported: 
    • 2: age
    • 4: dress (hat or glasses)
    • 6: mask
    • 7: hairstyle
    • 8: beard
    • 11: image type
    • 12: quality
    • 13: expression
    • 21: face image rotation angle (clockwise deflection angle). The value can be 0°, 90°, 180°, or 270°
```

## Examples

```bash
hcloud FRS DetectFaceByUrlIntl --cli-profile=profileName --project_id=value --image_url=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  faces.[N].attributes.dress.glass
    string    Whether a face wears glasses. Available values are: 
    • yes: with glasses 
    • dark: with sunglasses 
    • none: without glasses unknown
  faces.[N].attributes.dress.hat
    string    Whether a face wears a hat. Available values are: 
    • yes: with a hat 
    • none: without a hat 
    • unknown
  faces.[N].attributes.glass
    string    Whether a face wears glasses. Available values are: 
    • yes: with glasses 
    • dark: with sunglasses 
    • none: without glasses 
    • unknown
  faces.[N].attributes.hat
    string    Whether a face wears a hat. Available values are: 
    • yes: with a hat 
    • none: without a hat 
    • unknown
  faces.[N].attributes.age
    integer    Age.
  faces.[N].attributes.mask
    string    Whether a face wears a mask. Available values are: 
    • yes: with a mask 
    • none: without a mask 
    • unknown
  faces.[N].attributes.beard
    string    Whether a face wears a beard. 
    Available values are: 
    • yes: with a beard 
    • none: without a beard 
    • unknown
  faces.[N].attributes.phototype
    string    Image type. Available values are: 
    • idcard: ID photo 
    • monitor: camera surveillance 
    • internet photo: image form the internet
  faces.[N].attributes.quality.total_score
    number    Total face quality score. The value range is [0, 1]. A larger value indicates higher quality.
  faces.[N].attributes.quality.blur
    number    Blurring degree. The value range is [0, 1]. A larger value indicates a more serious blurring problem.
  faces.[N].attributes.quality.pose
    number    Posture. The value range is [0, 1]. A larger value indicates a more serious posture problem.
  faces.[N].attributes.quality.occlusion
    number    Lens block. The value range is [0, 1]. A larger value indicates a more serious lens block issue.
  faces.[N].attributes.quality.illumination
    number    Illumination. The value range is [0, 1]. A larger value indicates a more serious illumination problem.
  faces.[N].attributes.hair
    string    Hairstyle of the face: 
    • long: long hair 
    • short: short hair 
    • unknown
  faces.[N].attributes.expression.type
    string    The corresponding values are as follows:
    • neutral
    • happy
    • fear
    • surprise
    • sad
    • angry
    • disgust
    • unknown: The expression cannot be identified due to image quality problems.
  faces.[N].attributes.expression.probability
    number    Facial expression confidence score. The value range is [0, 1].
  faces.[N].attributes.face_angle
    integer    Rotation angle of a facial image (clockwise rotation angle). The value can be 0°, 90°, 180°, or 270°.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "faces": [
    {
      "bounding_box": {
        "height": 174,
        "top_left_x": 22,
        "top_left_y": 37,
        "width": 174
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "FRS.0019",
  "error_msg": "The service has not been subscribed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
