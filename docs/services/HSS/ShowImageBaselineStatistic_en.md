# ShowImageBaselineStatistic

Query the baseline check statistics, including weak passwords, password complexity, and configuration checks. To query the statistics of a single CI/CD image, you need to specify **image_type** and **image_id** parameters. To query the statistics of a single repository image, you need to specify the **image_type**, organization name, image name, and image version.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/baseline/statistic`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: private image repository
    - **shared_image**: shared image repository
      - **local_image**: local image
      - **instance_image**: enterprise image
    - **registry**: repository image
    - **local**: local image. It is used to query global data.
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
  --image_name
    optional    string    query    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --image_version
    optional    string    query    **Definition**
    Image tag name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    Enterprise repository instance ID. This API is not required for the SWR shared edition.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --namespace
    optional    string    query    **Definition**
    Specifies the organization name. If no image information is available, all images are queried.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowImageBaselineStatistic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowImageBaselineStatistic --skeleton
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
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowImageBaselineStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  image_weak_pwd
    integer    **Definition**
    Weak password detection
    **Range**
    The value range is 0 to 2,147,483,647.
  pwd_policy
    integer    **Definition**
    Password complexity policy
    **Range**
    The value range is 0 to 2,147,483,647.
  security_check
    integer    **Definition**
    Server configuration check.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_weak_pwd": 100,
  "pwd_policy": 58,
  "security_check": 60
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
