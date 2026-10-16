# ListVulAffectImageContainers

This API is used to view the containers associated with the images affected by a vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/vulnerability/{{image_id}}/containers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Image ID.
  --agent_id
    required    string    query    Agent ID
  --image_digest
    required    string    query    Image identifier.
  --image_name
    required    string    query    Image name.
  --image_version
    required    string    query    Image tag.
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

1. Run `hcloud HSS ListVulAffectImageContainers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulAffectImageContainers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "agent_id": "value",
    "enterprise_project_id": "value",
    "image_digest": "value",
    "image_name": "value",
    "image_version": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListVulAffectImageContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].container_name
    string    Container Name
  data_list.[N].container_id
    string    Container ID
  data_list.[N].cluster_name
    string    Cluster Name
  data_list.[N].cluster_id
    string    Specifies the cluster ID.
  data_list.[N].host_name
    string    Node name
  data_list.[N].public_ip
    string    Public IP address
  data_list.[N].private_ip
    string    Private IP
  data_list.[N].pod_name
    string    Pod name
  data_list.[N].pod_id
    string    pod id
  data_list.[N].namespace
    string    Namespaces
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "xxx",
      "cluster_name": "xxx",
      "container_id": "xxx",
      "container_name": "xxx",
      "host_name": "xxx",
      "namespace": "xxx",
      "pod_id": "xxx",
      "pod_name": "xxx",
      "private_ip": "xx",
      "public_ip": "xxx"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
