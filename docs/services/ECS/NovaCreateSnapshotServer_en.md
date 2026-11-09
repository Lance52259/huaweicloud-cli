# NovaCreateSnapshotServer

This API is used to create an image using an ECS. After the creation, you can use this image to create ECSs.
Images created using an ECS are stored on storage nodes as snapshots.

> NOTE:
> 
> This API is a native OpenStack API that is not applicable to the images on the public cloud platform.
> 
> - To create a system disk image or data disk image, use the IMS API (POST /v2/cloudimages/action). For details, see 'Creating an Image' in Image Management Service API Reference.
> - To create a full-ECS image, use the IMS API (POST /v1/cloudimages/wholeimages/action). For details, see 'Creating a Full-ECS Image' in Image Management Service API Reference.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST 06 /v2.1/{{project_id}}/servers/{{server_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_id
    required    string    path    Specifies the ECS ID.
  --createImage.name
    required    string    body    Specifies the image name with a length greater than 0 bytes and less than 243 bytes.
  --createImage.metadata.{*}
    optional    string    body    Specifies the image attribute with a length greater than 0 bytes and less than 255 bytes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaCreateSnapshotServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaCreateSnapshotServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "createImage": {
      "metadata": {
        "{*}": "value"
      },
      "name": "test-image-name"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaCreateSnapshotServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  image_id
    string    Specifies the local URL of the image, which is returned in the request header.
    
    This parameter is not supported in microversion 2.44 and later.
  Location
    string    Specifies the image UUID.
    
    This parameter is supported in microversion 2.45 and later.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "image_id": "ee10f19c-503c-44af-af2f-73d5e42f7a17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
