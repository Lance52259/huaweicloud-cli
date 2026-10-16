# ShowImageFilesStat

This API is used to query the image file statistics. For a CI/CD image, only the **image_id** parameter needs to be specified. The organization name, image name, and image tag are not required. For other image types, the organization name, image name, and image tag are mandatory.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/{{image_id}}/files-statistics`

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
      - **local_image**: local image
    - **instance_image**: enterprise image
    - **registry**: repository image
    - **local**: local image. It is used to query global data.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that the server belongs to.
    An enterprise project can be configured only after the enterprise project function is enabled.
    The default value of an enterprise project ID is **0**, indicating the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you only have the permissions for a specific enterprise project, to query a server in the project, specify the enterprise project ID. Otherwise, an error will be reported due to insufficient permission.
  --image_name
    optional    string    query    Image name.
  --namespace
    optional    string    query    Organization name.
  --tag_name
    optional    string    query    Image tag name
```

## Examples

1. Run `hcloud HSS ShowImageFilesStat --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowImageFilesStat --skeleton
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
    "namespace": "value",
    "tag_name": "value"
  }
}
```

```bash
hcloud HSS ShowImageFilesStat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_files_num
    integer    Total number of image files
  total_files_size
    integer    Image File Size
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_files_num": 11,
  "total_files_size": 11
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
