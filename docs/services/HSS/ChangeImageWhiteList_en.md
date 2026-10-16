# ChangeImageWhiteList

This API is used to modify the image whitelist configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/image/whitelists/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**
    Whitelist ID
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    **Default Value**
    N/A
  --global_image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **local**: local image
    - **registry**: repository image
    
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Whitelist type.
    **Constraints**
    N/A
    **Range**
    - **vulnerability**: vulnerability whitelist
    
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --description
    optional    string    body    Description of the whitelist.
  --image_info.[N].id
    optional    integer    body    **Definition**
    Repository image ID
    **Constraints**
    N/A
    **Range**
    Minimum value: 1; maximum value: 9223372036854775807
    **Default Value**
    N/A
  --image_info.[N].image_id
    optional    string    body    **Definition**
    Local image ID
    **Constraints**
    N/A
    **Range**
    Length: 0 to 64 characters
    **Default Value**
    N/A
  --image_info.[N].image_name
    optional    string    body    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    **Default Value**
    N/A
  --image_info.[N].image_type
    optional    string    body    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
      - **local_image**: local image
    - **private_image**: private image repository
    - **shared_image**: shared image repository
    - **instance_image**: enterprise repository
    - **harbor**: Harbor repository
    - **jfrog**: JFrog repository
    
    **Default Value**
    N/A
  --query_info.image_type
    optional    string    body    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: private image repository
    - **shared_image**: shared image repository
    - **instance_image**: enterprise repository
    - **harbor**: Harbor repository
    - **jfrog**: JFrog repository
    
    **Default Value**
    N/A
  --rule_type
    optional    string    body    **Definition**
    Whitelist rule type.
    **Constraints**
    N/A
    **Range**
    - **all_images**: The whitelist is applied to all images.
    - **specific_image_types**: The whitelist is applied to the specified image types (only supported for specified repository types).
    - **specific_images**: The whitelist is applied to the specified images.
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS ChangeImageWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ChangeImageWhiteList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "image_info": [
      {
        "id": 1,
        "image_id": "value",
        "image_name": "value",
        "image_type": "value"
      }
    ],
    "query_info": {
      "image_type": "value"
    },
    "rule_type": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "global_image_type": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ChangeImageWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
