# RunAddPicture

This API is used to add images.
You can use this API to import an image to the image library. The image can be stored in an OBS bucket in the same region or in the request body. Only the images in the image library can be searched for.
> - If the images to be added or searched are stored in an OBS bucket, you need to authorize the OBS bucket. On the **Instance Management** page of the ImageSearch management console, locate the target instance and click **Offline Import** in the **Operation** column. On the **Offline Import** page that is displayed, select an OBS bucket for storing data and click **Authorize**. If the button turns gray, the OBS access authorization is complete.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{instance_name}}/image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_name
    required    string    path    Instance name.
  --path
    required    string    body    Image URL, which is used as the ID of an index image in the image library. This parameter is mandatory.
    > - If the **file** parameter is specified, the image is obtained from the file and the path is used as the image index ID. Otherwise, you need to download the image. In this case, the path is used as the address for downloading the image. Currently, images can be downloaded only from OBS in the region where ImageSearch is located, and the path is used as the image index ID.
  --file
    optional    string    body    Base64 string of an image. Only the JPEG, JPG, PNG, and BMP formats are supported. The image resolution of the narrow sides of an image must be greater than or equal to 100 pixels, and that of the wide sides cannot exceed 2048 pixels.
  --tags
    optional    object    body    Custom image tag. The tags are key-value pairs. Up to 10 tag keys are supported and each key can have unlimited values. For example, if a tag key is "Animal", its values can be "Cat", "Dag", and "Bird".
    To add a tag key, do as follows:
    - Log in to the management console, click **Create Instance**, and customize a tag key.
    - L`og in to the management console. On the **Instance Management** page, click the target instance name. On the displayed basic information page, add a custom tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ImageSearch RunAddPicture/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunAddPicture/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file": "value",
    "path": "value",
    "tags": "value"
  },
  "path": {
    "instance_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ImageSearch RunAddPicture/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Calling result when the API is successfully called.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "Success"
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
