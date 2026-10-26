# ListImageBuildCommandRisksImages

This API is used to query the list of images affected by the image build command.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/build-command-risks/images`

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
    - **cicd **: CI/CD image
    - **registry**: repository image
    The value can contain 1 to 32 characters.
    
    **Default Value**
    N/A
  --rule_id
    required    string    query    **Definition**
    Risk detection rule ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    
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
    The value can contain 0 to 128 characters.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageBuildCommandRisksImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageBuildCommandRisksImages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageBuildCommandRisksImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total amount of image data affected by image build instructions
    **Range**
    0 to 2,147,483,547
  data_list.[N].namespace
    string    **Definition**
    Organization name
    **Range**
    The value contains 0 to 64 characters.
  data_list.[N].image_digest
    string    **Definition**
    Image digest.
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].image_name
    string    **Definition**
    Image name
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].image_version
    string    **Definition**
    Image version
    **Range**
    The value contains 0 to 128 characters.
  data_list.[N].image_type
    string    **Definition**
    Image type
    ** Value range**:
      - private_image
      - shared_image
      - instance_image: enterprise image
      - harbor
      - jfrog
      - cicd:
  data_list.[N].image_size
    integer    **Definition**
    Version Size
    **Range**
    0 to 9223372036854775807
  data_list.[N].latest_scan_time
    integer    **Definition**
    Last detection time, in ms.
    **Range**
    0 to 9223372036854775807
  data_list.[N].risk_detail_info.risk_num
    integer    **Definition**
    Total number of image build instruction risks
    **Range**
    0 to 2,147,483,547
  data_list.[N].risk_detail_info.risk_list.[N].remediation
    string    **Definition**
    Risk Handling Suggestion
    **Range**
    The value can contain 0 to 65,534 characters.
  data_list.[N].risk_detail_info.risk_list.[N].build_instruction
    string    **Definition**
    Risky build instructions
    **Range**
    The value can contain 0 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "image_digest": "sha256:xxx",
      "image_id": "xxx",
      "image_name": "my_image_name",
      "image_size": 152610175,
      "image_type": "private_image",
      "image_version": "3.2.0",
      "latest_scan_time": 1691748641788,
      "namespace": "library",
      "risk_detail_info": {
        "risk_list": [
          {
            "build_instruction": "--",
            "remediation": "Add the following line to the Dockerfile: USER \u003cnon root username\u003e"
          }
        ],
        "risk_num": 1
      }
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
