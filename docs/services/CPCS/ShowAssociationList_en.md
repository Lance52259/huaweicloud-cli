# ShowAssociationList

This API is used to query the list of binding relationships between cryptographic service clusters and applications.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/associations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    optional    string    query    Application ID.
  --cluster_id
    optional    string    query    Cryptographic cluster ID.
  --limit
    optional    integer    query    Number of returned records. The default value is **10**.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by **offset**. The default value is **0**.
  --sort_dir
    optional    string    query    Sorting direction, which can be:
    - **DESC**: descending order (default)
    - **ASC**: ascending order
  --sort_key
    optional    string    query    Sorting attribute, which can be:
    - **create_time**: Time when the application was created (default)
```

## Examples

1. Run `hcloud CPCS ShowAssociationList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowAssociationList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "cluster_id": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CPCS ShowAssociationList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of binding relationships that meet the conditions.
  result.[N].id
    string    Binding ID.
  result.[N].cluster_id
    string    Cluster ID.
  result.[N].cluster_name
    string    Cluster name.
  result.[N].app_id
    string    Application ID.
  result.[N].app_name
    string    Application name.
  result.[N].vpc_name
    string    VPC to which the application belongs.
  result.[N].subnet_name
    string    Subnet of the VPC to which the application belongs.
  result.[N].cluster_server_type
    string    Service to which the cluster belongs.
  result.[N].vpcep_address
    string    Access address.
  result.[N].update_time
    integer    UNIX timestamp when the binding is last updated, in ms.
  result.[N].create_time
    integer    UNIX timestamp when the binding is created, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "app_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "app_name": "test",
      "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcca",
      "cluster_name": "test",
      "cluster_server_type": "kms",
      "create_time": "1702181694618",
      "id": "",
      "subnet_name": "test",
      "update_time": "1702181694618",
      "vpc_name": "test",
      "vpcep_address": "https://192.168.9.10"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
