# ListAssociateRegistries

This API is used to obtain information about the image repository associated with an image synchronization task.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/image-sync/tasks/{{task_id}}/registries`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    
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
    Repository Name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --registry_type
    optional    string    query    **Definition**
    Image repository type. If this parameter is not specified, all types are returned by default. To query multiple types, separate them with commas (,).
    **Range**
    - Harbor harbor
    - Jfrog jfrog
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Other**: other repository
  --sync_status
    optional    string    query    **Definition**
    Synchronization status.
    **Constraints**
    N/A
    **Range**
    - **finished**: The synchronization is complete.
    - **running**: The synchronization is in progress.
    - **failed**: The synchronization failed.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAssociateRegistries --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAssociateRegistries --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "registry_name": "value",
    "registry_type": "value",
    "sync_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAssociateRegistries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].registry_id
    string    Image repository ID.
  data_list.[N].registry_name
    string    Image repository name.
  data_list.[N].registry_type
    string    **Definition**
    Image repository type.
    **Range**
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Harbor**: Harbor repository
    - **Jfrog**: JFrog repository
    - **Other**: other repository
  data_list.[N].sync_status
    string    Synchronization status. The options are as follows:
      - finished
      - running
      - failed
  data_list.[N].failed_reason
    string    Failure cause
  total_num
    integer    Total number of image repositories associated with the synchronization task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "registry_id": "mock-registry-id-swr-private",
      "registry_name": "Swr-private",
      "registry_type": "SwrPrivate",
      "sync_status": "finished"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
