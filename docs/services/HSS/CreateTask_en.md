# CreateTask

This API is used to create a task.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/common/task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --task_type
    required    string    body    Task type. The options are as follows:
    - cluster_scan: cluster scanning
    - iac_scan: IAC scanning
  --cluster_scan_info.cluster_id_list.[N]
    optional    array<string>    body    Cluster ID
  --cluster_scan_info.range_type
    optional    string    body    Scanning scope type. The options are as follows:
    - all_cluster: Scan all clusters that meet the scanning conditions.
    - specific_cluster: scans a specified cluster.
  --cluster_scan_info.scan_type_list.[N]
    optional    array<string>    body    Scan item type. The options are as follows:
    - cluster_vul: cluster vulnerability
    - risk_assessment: risk assessment
    - Benchmark: security compliance
  --iac_scan_info.file_id_list.[N]
    optional    array<string>    body    File ID.
  --iac_scan_info.file_type
    optional    string    body    File type. The options are as follows:
    - **dockerfile**: Dockerfile file
    - **k8s_yaml**: Kubernetes YAML file
```

## Examples

1. Run `hcloud HSS CreateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cluster_scan_info": {
      "cluster_id_list": [
        {}
      ],
      "range_type": "value",
      "scan_type_list": [
        {}
      ]
    },
    "iac_scan_info": {
      "file_id_list": [
        {}
      ],
      "file_type": "value"
    },
    "task_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    ID of the created task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
