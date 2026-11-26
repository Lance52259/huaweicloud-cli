# InstallPlugin

This API is used to install an add-on.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/install-plugin`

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
    Add-on name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --obs_url
    optional    string    body    **Definition**:
    OBS URL for installing the add-on.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --port
    optional    string    body    **Definition**:
    Add-on installation port.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --version
    optional    string    body    **Definition**:
    Add-on version.
    **Constraints**:
    N/A
    **Range**:
    The value contains 2 to 64 characters.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss InstallPlugin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss InstallPlugin --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "obs_url": "https://{obsEndpoint}/plugin.zip",
    "plugin_name": "MetaOQL",
    "port": "8080",
    "version": "1.0.0"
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
hcloud GaussDBforopenGauss InstallPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**:
    Workflow ID.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "84f1e139-ce56-42d7-9fa5-21a4fd7e3a0d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
