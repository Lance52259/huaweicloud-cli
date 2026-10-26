# CreateImageSynchronizeTask

This API is used to create an image synchronization task.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/image-sync/tasks`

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
  --sync_all_registries
    required    boolean    body    Synchronize all repository images. | true: Synchronize all images. false: Synchronize specified image repositories.
  --registry_info.[N].registry_id
    optional    string    body    Image repository ID.
  --registry_info.[N].registry_type
    optional    string    body    Image repository type. The options are as follows: SwrPrivate: SWR private; SwrShared: SWR shared; SwrEnterprise: SWR enterprise; Harbor; Jfrog; Other; cicd
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateImageSynchronizeTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateImageSynchronizeTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "registry_info": [
      {
        "registry_id": "value",
        "registry_type": "value"
      }
    ],
    "sync_all_registries": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateImageSynchronizeTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
