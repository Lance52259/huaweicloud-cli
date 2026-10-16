# ListImageBasicImage

This API is used to query the basic image information. For a CI/CD image, its image type and image ID should be specified to uniquely identify the image. For a repository image, its image type, organization name, image name, and image tag should be specified to uniquely identify the image.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/{{image_id}}/basic-image`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    Region ID
  --image_id
    required    string    path    Image ID.
  --image_type
    required    string    query    Image type. Its value can be:
    - **private_image**: private image repository
    - **shared_image**: shared image repository
    - **instance_image**: enterprise image
    - **cicd **: CI/CD image
    - **harbor**: Harbor repository image
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    The default value of an enterprise project ID is **0**, indicating the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you only have the permissions for a specific enterprise project, to query a server in the project, specify the enterprise project ID. Otherwise, an error will be reported due to insufficient permission.
  --image_name
    optional    string    query    Image name.
  --image_version
    optional    string    query    Image tag name
  --limit
    optional    integer    query    Number of records displayed on each page.
  --namespace
    optional    string    query    Organization name.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --os_name
    optional    string    query    OS name
```

## Examples

1. Run `hcloud HSS ListImageBasicImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageBasicImage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "os_name": "value"
  }
}
```

```bash
hcloud HSS ListImageBasicImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].os_name
    string    OS of a basic image
  data_list.[N].os_version
    string    OS version of a basic image
  data_list.[N].layer_digest
    string    Layer digest of a basic image
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "layer_digest": "sha256:27833a3ba0a545deda33bb01eaf95a14d05d43bf30bce9267d92d17f069fe897",
      "os_name": "Debian",
      "os_version": "9"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
