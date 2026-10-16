# ListDevServerImages

This API is used to obtain information about all available Lite Server images in the system. It is used when you need to know the available Lite Server images so that you can select a proper image when creating or adjusting a Lite Server instance. Before using this API, ensure that you have logged in to the system and have the permission to query images. After the query, the API returns information about all available Lite Server images, including the image ID, name, and architecture type. If you do not have the permission to perform the operation or no image is available in the system, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/images`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_name
    optional    string    query    **Definition**: Specification name
    **Constraints**: ^.{1, 128}$
    **Range**: N/A
    **Default Value**: N/A
  --server_type
    optional    string    query    **Definition**: Server type
    **Constraints**: N/A
    **Range**:
    - **BMS**
    - **ECS**
    - **HPS**
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ListDevServerImages --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: N/A
  data.[N].arch
    string    **Definition**: Architecture type of a server image.
    **Range**:
    - **ARM**
    - **X86**
  data.[N].image_id
    string    **Definition**: Server image ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].name
    string    **Definition**: Server image name. 
    **Constraints**: N/A
    **Range**: 1 to 256 characters
    **Default Value**: N/A
  data.[N].server_type
    string    **Definition**: Server type.
    **Range**:
    - **BMS**: BMS
    - **ECS**: ECS
    - **HPS**: supernode server
  data.[N].status
    string    **Definition**: Server image status.
    **Range**:
    - ACTIVE
    - INACTIVE
  pages
    integer    **Definition**: Total number of pages.
    **Range**: N/A
  size
    integer    **Definition**: Number of records on each page.
    **Range**: N/A
  total
    integer    **Definition**: Total number of records.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 1,
  "data": [
    {
      "arch": "ARM",
      "image_id": "d7811cdb-b0c6-44fe-9931-1f3b2b6ef477",
      "name": "ModelArts_Lite Server-Euler2.8_aarch64_CPU-20220913175531",
      "server_type": "ECS",
      "status": "ACTIVE"
    },
    {
      "arch": "X86",
      "image_id": "83f4aa72-53ec-4806-85b5-3f84082ba964",
      "name": "ModelArts_Lite Server-custom_x86_64_NPU-20230207093857",
      "server_type": "ECS",
      "status": "ACTIVE"
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 21
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
