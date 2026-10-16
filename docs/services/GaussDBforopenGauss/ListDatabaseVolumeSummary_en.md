# ListDatabaseVolumeSummary

This API is used to query data disk space usage.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/database-volume-summary`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud GaussDBforopenGauss ListDatabaseVolumeSummary --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_disk_capacity
    string    **Definition**:
    Total data disk capacity.
    **Range**:
    N/A
  data_disk_usage
    string    **Definition**:
    Data disk usage.
    **Range**:
    N/A
  space_usage_growth_per_day
    string    **Definition**:
    Daily average space usage increase.
    **Range**:
    N/A
  estimated_remaining_days
    string    **Definition**:
    Available days of storage.
    **Range**:
    N/A
  cn_components.[N].node_name
    string    **Definition**:
    Node name.
    **Range**:
    N/A
  cn_components.[N].node_id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  cn_components.[N].component_id
    string    **Definition**:
    Component ID.
    **Range**:
    N/A
  dn_components.[N].node_name
    string    **Definition**:
    Node name.
    **Range**:
    N/A
  dn_components.[N].node_id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  dn_components.[N].component_id
    string    **Definition**:
    Component ID.
    **Range**:
    N/A
  dn_components.[N].role
    string    **Definition**:
    Component role.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cn_components": [],
  "data_disk_capacity": "40",
  "data_disk_usage": "3.32",
  "dn_components": [
    {
      "component_id": "dn_6002",
      "node_id": "21f7817280ba4cd2808324ba281861ccno14",
      "node_name": "gauss-13c7_root_1",
      "role": "slave"
    },
    {
      "component_id": "dn_6003",
      "node_id": "9de98982ab7c4800b1a37f302f767b22no14",
      "node_name": "gauss-13c7_root_2",
      "role": "slave"
    },
    {
      "component_id": "dn_6004",
      "node_id": "0d0d131af1254f7d8ccf2d407728189fno14",
      "node_name": "gauss-13c7_readonly_4",
      "role": "slave"
    },
    {
      "component_id": "dn_6001",
      "node_id": "e0bae32b6bce4ae4bc6444042edee55fno14",
      "node_name": "gauss-13c7_root_0",
      "role": "master"
    }
  ],
  "estimated_remaining_days": "72.29",
  "space_usage_growth_per_day": "0.5074"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
