# AddImageWhiteLists

This API is used to add an image to the whitelist. Currently, only the vulnerability whitelist is supported.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/whitelists`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --rule_type
    required    string    body    **Definition**
    Whitelist rule type.
    **Constraints**
    N/A
    **Range**
    - **all_images**: The whitelist is applied to all images.
    - **specific_image_types**: The whitelist is applied to the specified image types (only supported for specified repository types).
    - **specific_images**: The whitelist is applied to the specified images.
    
    **Default Value**
    N/A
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
  --vul_ids.[N]
    optional    array<string>    body    Vulnerability ID
  --vul_type
    optional    string    body    **Definition**
    Vulnerability type (used only when the vulnerability whitelist is queried)
    **Constraints**
    N/A
    **Range**
    - **linux_vul**: Linux vulnerability
    - **app_vul**: application vulnerability
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS AddImageWhiteLists --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddImageWhiteLists --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "some description",
    "image_info": [
      {
        "id": 0,
        "image_id": "string",
        "image_name": "image_name",
        "image_type": "string"
      }
    ],
    "query_info": {
      "image_type": "string"
    },
    "rule_type": "specific_images",
    "vul_ids": [
      {}
    ],
    "vul_type": "linux_vul"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "global_image_type": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS AddImageWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
