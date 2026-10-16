# ShowCicdConfiguration

This API is used to query CI/CD configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/cicd/configurations/{{cicd_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cicd_id
    required    string    path    **Definition**
    CI/CD identifier.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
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
```

## Examples

```bash
hcloud HSS ShowCicdConfiguration --cli-profile=profileName --project_id=value --cicd_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cicd_id
    string    **Definition**
    CI/CD identifier.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  cicd_name
    string    **Definition**
    CI/CD name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    
    **Default Value**
    N/A
  associated_images_num
    integer    **Definition**
    Number of associated images to be scanned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,147,483,647.
    
    **Default Value**
    N/A
  vulnerability_whitelist.[N]
    array<string>    **Definition**
    Vulnerability whitelist.
    **Constraints**
    N/A
    **Range**
    The number of whitelist items ranges from 0 to 1,000.
    
    **Default Value**
    N/A
  vulnerability_blocklist.[N]
    array<string>    **Definition**
    Vulnerability blacklist.
    **Constraints**
    N/A
    **Range**
    The number of blacklist items ranges from 0 to 1,000.
    
    **Default Value**
    N/A
  image_whitelist.[N]
    array<string>    **Definition**
    Image whitelist.
    **Constraints**
    N/A
    **Range**
    The number of whitelist items ranges from 0 to 1,000.
    
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "associated_images_num": 5,
  "cicd_id": "XXX",
  "cicd_name": "test",
  "image_whitelist": [
    "swr.cn-north-4.myhuaweicloud.com/hwofficial/base-node-problem-detector:latest"
  ],
  "vulnerability_blocklist": [
    "DSA-4633-1"
  ],
  "vulnerability_whitelist": [
    "DSA-4633-1"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
