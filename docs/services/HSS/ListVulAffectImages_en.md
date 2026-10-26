# ListVulAffectImages

This API is used to view the list of images affected by vulnerabilities.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    
    - **local**: local image
    - **registry**: repository image
    - **cicd**: CI/CD image
    - **cluster**: cluster image
    **Default Value**
    N/A
  --is_handled
    required    boolean    query    **Definition**
    Query handled/unhandled images.
    **Constraints**
    N/A
    **Range**
    - **true**: Query handled images.
    - **false**: Query unhandled images.
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
    - **app_vul**: application vulnerability
    - **linux_vul**: system vulnerability
    **Default Value**
    N/A
  --vul_id
    required    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    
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
  --image_id
    optional    string    query    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --registry_name
    optional    string    query    **Definition**
    Image repository name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    
    **Default Value**
    N/A
  --registry_type
    optional    string    query    **Definition**
    Image repository type.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    
    **Default Value**
    
    N/A
  --repair_necessity
    optional    string    query    **Definition**
    Severity.
    **Constraints**
    N/A
    **Range**
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
    - **Critical**: critical
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Processing status of the image corresponding to the vulnerability.
    **Constraints**
    N/A
    **Range**
    - **vul_status_unfix**: not handled
    - **vul_status_ignored**: ignored
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulAffectImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulAffectImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "is_handled": true,
    "limit": 1,
    "offset": 1,
    "registry_name": "value",
    "registry_type": "value",
    "repair_necessity": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulAffectImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 0 to 512 characters
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].repair_necessity
    string    **Definition**
    Severity.
    **Range**
    - **Low**: low-risk
    - **Medium**: medium-risk
    - **High**: high-risk
    - **Critical**: critical
  data_list.[N].container_num
    integer    **Definition**
    Number of associated containers
    **Range**
    Value range: 0-2147483547
  data_list.[N].image_digest
    string    **Definition**
    Image identifier.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].image_version
    string    **Definition**
    Image tag.
    **Range**
    Length: 0 to 64 characters
  data_list.[N].agent_id
    string    **Definition**
    Agent ID
    **Range**
    Length: 0 to 128 characters
  data_list.[N].status
    string    **Definition**
    Vulnerability status.
    **Range**
    - **vul_status_unfix**: not handled
    - **vul_status_ignored**: ignored
  data_list.[N].first_scan_time
    string    **Definition**
    First scan time (timestamp, in milliseconds).
    **Range**
    Length: 0 to 32 characters
  data_list.[N].latest_scan_time
    string    **Definition**
    Latest scan time (timestamp, in milliseconds).
    **Range**
    Length: 0 to 32 characters
  data_list.[N].image_type
    string    **Definition**
    Image type.
    **Range**
    - **local_image**: local image
    - **registry**: repository image
    - **cicd**: CI/CD image
  data_list.[N].image_size
    string    **Definition**
    Image size
    **Range**
    Length: 0 to 128 characters
  data_list.[N].organization
    string    **Definition**
    Belongs to Organization
    **Range**
    Length: 0 to 256 characters
  data_list.[N].registry_type
    string    **Definition**
    Image repository type.
    **Range**
    - **Harbor**: harbor
    - **Jfrog**: jfrog
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Other**: other repository
  data_list.[N].registry_name
    string    **Definition**
    Registry name.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].is_multi_arch
    string    **Definition**
    Multi-architecture or not
    **Range**
    - **true**: multi-architecture
    - **false**: not multi-architecture
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].cluster_name
    string    **Definition**
    Cluster Name
    **Range**
    Length: 0 to 256 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "9e74293xxxxxx94e3d0869d03989xxxxxxb27a6cbc201d9xxxxx5296xxxxxxxx",
      "container_num": 1,
      "first_scan_time": "1754563675226",
      "image_digest": "sha256:d5cfb6xxxxa9c1xxxx2d7a6bf326f7xxxx8b0910986xxxx89b446150xxxxb969",
      "image_id": "77eaxxxx-50xx-4xxa-9cxx-c2012bxxxxb2",
      "image_name": "swr.cn-north-4.myhuaweicloud.com/hss_container_org/hostguard",
      "image_size": "420717590",
      "image_type": "local_image",
      "image_version": "3.2.20",
      "latest_scan_time": "1754894967975",
      "organization": "hss_container_org",
      "registry_name": "Swr-private",
      "registry_type": "SwrPrivate",
      "repair_necessity": "Critical",
      "status": "vul_status_unfix",
      "vul_id": "EulerOS-SA-2023-3326"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
