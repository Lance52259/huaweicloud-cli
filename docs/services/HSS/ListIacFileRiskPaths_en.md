# ListIacFileRiskPaths

This API is used to obtain the risk path list of IAC files.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/iac/file/risk/paths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file_id
    required    string    query    **Definition**
    File ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --rule_id
    required    string    query    **Definition**
    Risk detection rule ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    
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
  --namespace
    optional    string    query    Namespace to which the resource belongs
  --resource_name
    optional    string    query    Resource name
  --resource_type
    optional    string    query    Resource type
```

## Examples

1. Run `hcloud HSS ListIacFileRiskPaths --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListIacFileRiskPaths --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "resource_name": "value",
    "resource_type": "value",
    "rule_id": "value"
  }
}
```

```bash
hcloud HSS ListIacFileRiskPaths --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of risky file paths
  data_list.[N].resource_name
    string    Resource name
  data_list.[N].resource_type
    string    Resource type
  data_list.[N].namespace
    string    Namespace to which the resource belongs
  data_list.[N].hit_rule
    string    Risk matching rule
  data_list.[N].hit_path
    string    Path with risks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "hit_path": "spec.containers[0].command[1]",
      "hit_rule": "The API server container gphtest has insecure-port flag enabled",
      "namespace": "kube-system",
      "resource_name": "kube-apiserver-ecs-gph-k8s-master",
      "resource_type": "Pod"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
