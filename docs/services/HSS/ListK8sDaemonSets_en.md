# ListK8sDaemonSets

This API is used to query the basic information list of daemonsets.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/daemonsets`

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
  --cluster_name
    optional    string    query    **Definition**
    Name of the cluster that a resource belongs to, which is used as a query parameter.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    None
  --daemonset_name
    optional    string    query    **Definition**
    DaemonSet name, which is used as a query parameter.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    None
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
  --namespace_name
    optional    string    query    **Definition**
    Namespace name, which is used as a query parameter.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    None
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

Run `hcloud HSS ListK8sDaemonSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListK8sDaemonSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "daemonset_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace_name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListK8sDaemonSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total DaemonSets
  data_list.[N].name
    string    **Definition**
    DaemonSet name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].namespace_name
    string    **Definition**
    Namespace name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].cluster_id
    string    **Definition**
    Unique ID of a cluster, which is used to identify a cluster instance that a DaemonSet belongs to.
    **Range**
    The value is a 36-bit string that complies with the UUID format.
  data_list.[N].cluster_type
    string    **Definition**
    Deployment type of the cluster that the DaemonSet belongs to. It is used to distinguish the clusters of different cloud vendors or deployment modes.
    **Range**
    **Kubernetes** (native cluster), **cce** (CCE cluster), **ali** (Alibaba Cloud cluster), **tencent** (Tencent Cloud cluster), **azure** (Microsoft Cloud cluster), **aws** (Amazon cluster), **self_built_hw** (Huawei Cloud on-premises cluster), and **self_built_idc** (IDC on-premises cluster)
  data_list.[N].cluster_name
    string    **Definition**
    Cluster name
    **Range**
    The value is a string of 0 to 256 characters.
  data_list.[N].status
    string    **Definition**
    DaemonSet status, which is used to identify the health of the current instance.
    **Range**
    **Running** (normal), **Failed** (abnormal)
  data_list.[N].pods_num
    integer    **Definition**
    Total number of pod instances corresponding to a DaemonSet.
    **Range**
    Non-negative integer. The minimum value is 0 and the upper limit depends on cluster resources.
  data_list.[N].image_name
    string    **Definition**
    Full name of the container image used by the DaemonSet instance, including the image repository, image name, and tag.
    **Range**
    A string that complies with the naming rules of the container image, containing 1 to 256 characters.
  data_list.[N].match_labels.[N].key
    string    Tag name
  data_list.[N].match_labels.[N].val
    string    The tag value.
  data_list.[N].create_time
    integer    **Definition**
    Time when a DaemonSet resource was created.
    **Range**
    The value is a non-negative long integer in millisecond-level timestamp format, corresponding to the number of milliseconds since UTC time 1970-01-01 00:00:00.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "a03efb0c-xxxx-xxxx-xxxx-0255ac100b0b",
      "cluster_name": "glz-2451",
      "cluster_type": "cce",
      "create_time": 1720765124000,
      "image_name": "base-node-problem-detector:1.19.8",
      "match_labels": [
        {
          "key": "app.kubernetes.io/name",
          "val": "npd"
        },
        {
          "key": "app.kubernetes.io/instance",
          "val": "cceaddon-npd"
        }
      ],
      "name": "cceaddon-npd",
      "namespace_name": "kube-system",
      "pods_num": 7,
      "status": "Running"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
