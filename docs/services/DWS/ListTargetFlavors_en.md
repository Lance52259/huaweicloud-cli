# ListTargetFlavors

Query the list of target specifications that support conversion. The flavor list returned by the interface contains at most 20 entries.
**Constraints**:
When cluster_id is not present: All target specifications that support conversion can be queried. However, some specifications may be sold out and unavailable due to quota or other reasons.
When cluster_id is present: The target specification with sufficient quota in the AZ where the cluster resides is automatically associated.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/flavors/{{flavor_id}}/target-flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    required    string    path    **Parameter Description**:
    Current flavor ID of the cluster.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --cluster_id
    optional    string    query    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    If this parameter is not provided, all target specifications that support conversion can be queried. However, some specifications may be sold out and unavailable due to quota or other reasons.
    When the cluster ID is provided, the target specification with sufficient quota in the AZ where the cluster resides is automatically associated.
    **Value Range**:
    N/A.
    **Default Value**:
    null
```

## Examples

```bash
hcloud DWS ListTargetFlavors --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Parameter Description**:
    Flavor count.
    **Value Range**:
    N/A.
  flavors.[N].id
    string    **Parameter Description**:
    Flavor ID.
    **Value Range**:
    N/A.
  flavors.[N].name
    string    **Parameter Description**:
    Flavor code.
    **Value Range**:
    N/A.
  flavors.[N].vcpus
    string    **Parameter Description**:
    CPU count.
    **Value Range**:
    N/A.
  flavors.[N].ram
    string    **Parameter Description**:
    Memory size.
    **Value Range**:
    N/A.
  flavors.[N].is_current_flavor
    boolean    **Parameter Description**:
    Whether this is the current flavor.
    **Value Range**:
    N/A.
  change_mode
    string    **Parameter Description**:
    Flavor change mode.
    **Value Range**:
    online: online change;
    offline: offline change;
    all: both online change and offline change are supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "change_mode": "all",
  "count": 1,
  "flavors": [
    {
      "id": "4e26f8d5-d64f-458e-80e7-26680b46cd58",
      "is_current_flavor": false,
      "name": "dwsx2.xlarge",
      "ram": "32",
      "vcpus": "4"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
