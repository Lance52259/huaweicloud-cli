# RunSearchPicture

This API is used to search for similar images from the image library.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_name}}/image/search`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_name
    required    string    path    Instance name.
  --box.height
    optional    integer    body    Height of an area, in pixels.
  --box.width
    optional    integer    body    Width of an area, in pixels.
  --box.x
    optional    integer    body    Minimum value of the horizontal (x) coordinate in an area, in pixels.
  --box.y
    optional    integer    body    Minimum value of the vertical (y) coordinate in an area, in pixels.
  --file
    optional    string    body    Base64 string of an image. Only the JPEG, JPG, PNG, and BMP formats are supported. The image resolution of the narrow sides of an image must be greater than or equal to 100 pixels, and that of the wide sides cannot exceed 2048 pixels. Configure either this parameter or **path**. If both parameters exist, **file** prevails.
  --is_crop
    optional    boolean    body    Indicates whether to specify an area (parameter **box**) in an image for search. The default value is **false**. This parameter is valid only for certain models.  - **true**: Use the specified area (parameter **box**) in the image for search.  - **false**: Use the full image for search.
  --limit
    optional    integer    body    Number of retrieved images. The value is an integer ranging from 1 to 100. The default value is **10**.
  --offset
    optional    integer    body    Offset, which specifies the start position of the search result. The value is an integer greater than or equal to 0. The default value is **0**.
  --path
    optional    string    body    Image URL, which is the index ID of an image in the image library. Configure either this parameter or **file**. If both parameters exist, **file** prevails.
  --tags
    optional    object    body    Custom image tag. A maximum of 10 tags can be customized. The tags are key-value pairs. To add a tag key, do as follows: - Log in to the management console, click **Create Instance**, and customize a tag key. - Log in to the management console. On the **Instance Management** page, click the target instance name. On the displayed basic information page, add a custom tag. This parameter is mandatory when the image tag is used for search.
```

## Examples

1. Run `hcloud ImageSearch RunSearchPicture/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunSearchPicture/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "box": {
      "height": 1,
      "width": 1,
      "x": 1,
      "y": 1
    },
    "file": "value",
    "is_crop": true,
    "limit": 1,
    "offset": 1,
    "path": "value",
    "tags": "value"
  },
  "path": {
    "instance_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ImageSearch RunSearchPicture/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of search records.
  result.[N].path
    string    Path of the searched image.
  result.[N].sim
    number    Similarity between the original image and the searched image. A value close to 1 indicates high similarity.
  result.[N].tags
    object    Custom tag name and content.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "result": [
    {
      "path": "https://BucketName.obs.myhuaweicloud.com/CBL025106G/CBL025106G_2.JPG",
      "sim": 0.51263,
      "tags": {
        "test-tags": "test-image"
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IS.0003",
  "error_msg": "Arguments of path can not be null."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
