# InstallKernelPlugin

This API is used to install a database plug-in.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/kernel-plugin`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --plugin_name
    required    string    body    **Definition**:
    Plug-in package name.
    **Constraints**:
    N/A
    **Range**:
    postgis: PostGIS is a geographic information system (GIS) add-on developed by SuperMap. It enhances geospatial data storage and management, supports 2D/3D integrated spatial data storage, and provides advanced GIS features to standard relational databases.
    **Default Value**:
    N/A
  --sha_256
    required    string    body    **Definition**:
    SHA-256 string corresponding to the plug-in package.  Contact the third-party vendor to obtain the SHA-256 character string of the plug-in package. For details about the contact information, see [KooGallery](https://marketplace.huaweicloud.com/intl/contents/52355097-0709-4ab9-aca5-ff419221d7ff#productid=OFFI1015805287011282944) > Support > Support Range.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --url
    required    string    body    **Definition**:
    URL of the plug-in installation package. The URL must be a shared object URL of OBS buckets.  For details, see [Sharing Objects with Anonymous Users Using URLs](https://support.huaweicloud.com/intl/en-us/usermanual-obs/obs_03_0319.html).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss InstallKernelPlugin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss InstallKernelPlugin --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "plugin_name": "postgis",
    "sha_256": "string",
    "url": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss InstallKernelPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    Job ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "bf26cf3c-d046-4080-bb45-f114be7afa5f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
