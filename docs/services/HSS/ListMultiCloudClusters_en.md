# ListMultiCloudClusters

This API is used to query multi-cloud clusters.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/kubernetes/multi-cloud/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    optional    string    query    Cluster ID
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListMultiCloudClusters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListMultiCloudClusters --skeleton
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
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListMultiCloudClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total clusters
  data_list.[N].cluster_id
    string    Cluster ID
  data_list.[N].cluster_name
    string    Cluster Name
  data_list.[N].provider
    string    Service provider
  data_list.[N].server
    string    API server address of a cluster
  data_list.[N].image_repo
    string    Image repository address
  data_list.[N].status
    string    **Definition**
    Connection status of ANP-Agent
    **Range**
    - **not_connect**: not connected
    - **connect_success**: connected
    - **connect_fail**: Connection failed.
    - **connect_disruption**: Connection interrupted.
  data_list.[N].version
    string    ANP-Agent version
  data_list.[N].current_expiration_date
    integer    End time of the current validity period
  data_list.[N].certificate_expiration_date
    integer    End time of the certificate validity period
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "certificate_expiration_date": 1814080859608,
      "cluster_id": "b075094b-d21a-499a-9006-624089c94402",
      "cluster_name": "ywk-55555",
      "current_expiration_date": 1814080859608,
      "image_repo": "swr.cn-north-7.myhuaweicloud.com",
      "provider": "self_built_hw",
      "server": "https://lb.kubesphere.local:6443",
      "status": "not_connect",
      "version": "0.0.2"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
