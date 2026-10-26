# ListServerlessAsset

This API is used to query the serverless asset list. (This API has been deprecated.)

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/serverless/asset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset dimension.
    **Constraints**
    N/A
    **Range**
    - **container**: container dimension
    - **pod**: pod instance dimension
    **Default Value**
    container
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
    Number of records displayed on each page. The default value is **10**.
    **Constraints**
    N/A
    **Range**
    The value is an integer in the range [10, 200].
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListServerlessAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListServerlessAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListServerlessAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of containers.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].container_name
    string    **Definition**
    Container name.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].container_status
    string    **Definition**
    Container status
    **Range**
    - **Running**: running
    - **Terminated**
    - **Waiting**
  data_list.[N].workload_id
    string    **Definition**
    Workload ID.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].workload_name
    string    **Definition**
    Workload Name
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].workload_type
    string    **Definition**
    Workload Type
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].cluster_name
    string    **Definition**
    Cluster.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].namespace
    string    **Definition**
    Namespace.
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].pod_id
    string    **Definition**
    pod id
    **Range**
    The value can contain 0 to 64 characters.
  data_list.[N].pod_name
    string    **Definition**
    Instance
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].pod_ip
    string    **Definition**
    Instance IP address.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].image_id
    string    **Definition**
    Image ID.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 4,071,095,999,000.
  data_list.[N].labels
    string    **Definition**
    Tag list
    **Range**
    The value can contain 0 to 255 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "23e024c5-0bd0-11f0-ab99-0255ac1001b3",
      "cluster_name": "hss-test-cluster",
      "container_id": "7b64a80a9b78cd0a2bab2c6ae79969faf028130f08bcab676bb06b850a6ed222",
      "container_name": "hss-test",
      "container_status": "Running",
      "create_time": 1761535684279,
      "image_id": "ee767c0a1695c44d159a2d144eece4511bb303c23fcacf324dcdbd33b117fa6d",
      "image_name": "hss-tomcat",
      "labels": "string",
      "namespace": "aaa",
      "pod_id": "f94a8937-0380-47b8-9425-24bce282941d",
      "pod_ip": "192.168.1.1",
      "pod_name": "image-sync-job-test",
      "workload_id": "6578swaqcd0a2basw82938swq8130f08bcabssw1qzwew",
      "workload_name": "hss-test",
      "workload_type": "deployment"
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
