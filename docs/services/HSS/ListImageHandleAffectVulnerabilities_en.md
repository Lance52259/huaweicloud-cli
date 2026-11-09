# ListImageHandleAffectVulnerabilities

This API is used to query the list of vulnerabilities affected by image vulnerability handling operations.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/vulnerability/handle-affect-vulnerabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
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
  --image_name
    optional    string    query    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 512 characters
    
    **Default Value**
    N/A
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 512 characters
    
    **Default Value**
    N/A
  --image_type
    required    string    body    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **local**: local image
    - **registry**: repository image
    - **cicd **: CI/CD image
    **Default Value**
    N/A
  --operate_type
    required    string    body    **Definition**
    Actions taken to handle the vulnerability
    **Constraints**
    N/A
    **Range**
    
    - **ignore**: ignore
    - **not_ignore**: unignore
    - **manual_repair**: manual fix
    - **add_to_whitelist**: whitelist
    **Default Value**
    N/A
  --select_type
    required    string    body    **Definition**
    Type of vulnerability handling scope
    **Constraints**
    N/A
    **Range**
    - **all_vul**: Handle all vulnerabilities.
    - **specific_image_all_vul**: Handle all the vulnerabilities of a specified image.
    - **specific_vul_all_image**:: Handle all the images of a specified vulnerability.
    - **vul_view**: Specify the vulnerabilities and images to be handled in the vulnerability dimension.
    - **image_view**: Specify the vulnerabilities and images to be handled in the image dimension.
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
    - **linux_vul**: Linux vulnerability
    - **app_vul**: application vulnerability
    **Default Value**
    N/A
  --handle_status
    optional    string    body    **Definition**
    Status of vulnerabilities to be handled
    **Constraints**
    N/A
    **Range**
    - **unhandled**: vulnerability to be handled
    - **handled**: handled vulnerabilities
    **Default Value**
    N/A
  --image_data_list.[N].image_id
    optional    string    body    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 512 characters
    
    **Default Value**
    N/A
  --image_data_list.[N].vul_id_list.[N]
    optional    array<string>    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
  --image_id_list.[N]
    optional    array<string>    body    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 512 characters
    
    **Default Value**
    N/A
  --remark
    optional    string    body    **Definition**
    Description of the handling operation.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 512 characters
    
    **Default Value**
    N/A
  --vul_data_list.[N].image_id_list.[N]
    optional    array<string>    body    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 512 characters
    
    **Default Value**
    N/A
  --vul_data_list.[N].vul_id
    optional    string    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
  --vul_id_list.[N]
    optional    array<string>    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageHandleAffectVulnerabilities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageHandleAffectVulnerabilities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "handle_status": "unhandled",
    "image_data_list": [
      {
        "image_id": "ff8xxxx4-376c-xxxx-adxx-15ae3xxxx18c",
        "vul_id_list": [
          {}
        ]
      }
    ],
    "image_id_list": [
      {}
    ],
    "image_type": "local",
    "operate_type": "ignore",
    "remark": "some tips.",
    "select_type": "image_view",
    "type": "linux_vul",
    "vul_data_list": [
      {
        "image_id_list": [
          {}
        ],
        "vul_id": "DSA-5139-1"
      }
    ],
    "vul_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_name": "value",
    "limit": 1,
    "offset": 1,
    "vul_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageHandleAffectVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_vul_num
    integer    **Definition**
    Total number of vulnerabilities in images.
    **Range**
    Minimum value: 0; maximum value: 2147483547
  vul_num
    integer    **Definition**
    Number of vulnerabilities
    **Range**
    Minimum value: 0; maximum value: 2147483547
  image_num
    integer    **Definition**
    Number of images
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    Length: 0 to 512 characters
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 0 to 512 characters
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    Length: 0 to 512 characters
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    Length: 0 to 512 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "image_id": "b1ae2e05-e367-4c03-acb7-b3911fd4441b",
      "image_name": "mysql/mysql-server",
      "vul_id": "HCVD-APP-CVE-2023-22005",
      "vul_name": "CVE-2023-22005"
    },
    {
      "image_id": "b1ae2e05-e367-4c03-acb7-b3911fd4441b",
      "image_name": "mysql/mysql-server",
      "vul_id": "HCVD-APP-CVE-2023-22008",
      "vul_name": "CVE-2023-22008"
    }
  ],
  "image_num": 1,
  "total_vul_num": 2,
  "vul_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
