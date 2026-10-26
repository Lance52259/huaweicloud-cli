# ShowImageUploadCommand

This API is used to obtain the image upload commands of the components required for image repository access and scanning.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/registries/image-upload-command`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --namespace
    required    string    query    **Definition**
    Image repository project, which is used to specify the image repository directory that the scan component is to be uploaded to.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --password
    required    string    query    **Definition**
    Password for logging in to the image repository. The password is used only to generate commands. HSS does not store your image repository password.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
  --registry_addr
    required    string    query    **Definition**
    Image Repository Address
    **Constraints**
    URL or IP:Port. Example: myharbor.com
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --username
    required    string    query    **Definition**
    Username for logging in to the image repository.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowImageUploadCommand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowImageUploadCommand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "namespace": "value",
    "password": "value",
    "registry_addr": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowImageUploadCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  image_command
    string    **Definition**
    Command for uploading an image
    **Range**
    Length: 1 to 1024 characters
  images_download_url
    string    **Definition**
    Image download link
    **Range**
    Length: 1 to 256 characters
  swr_image_pull_command
    string    **Definition**
    Command for obtaining an image from SWR.
    **Range**
    Length: 1 to 1024 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_command": "docker load xxx",
  "images_download_url": "https://xxx.zip",
  "swr_image_pull_command": "docker pull xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
