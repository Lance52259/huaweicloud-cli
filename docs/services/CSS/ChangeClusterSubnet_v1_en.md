# ChangeClusterSubnet

This interface can be used to bind new subnets to added nodes in scenarios such as switching cluster subnets, expanding clusters, or adding nodes after the cluster has been successfully created.

>Subnets within the same VPC are connected by default. Please ensure that the new subnet is network-connected to your business system. Additionally, clusters that have enabled automatic IPv6 address creation can only switch to new subnets that have IPv6 enabled.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/subnet/change`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Explanation**：
    Cluster ID to be switched. For details about how to obtain the project ID and name, see [Obtaining the Project ID and Name](css_03_0071.xml).
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    Cluster ID.
    **Default value**：
    Not involved
  --subnet_id
    required    string    body    **Parameter Explanation**：
    Subnet ID.
    **Constraints and limitations**：
    The format is the standard UUID format:xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    **Range of values**：
    The format is the standard UUID format:xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    **Default value**：
    Not involved
```

## Examples

```bash
hcloud CSS ChangeClusterSubnet/v1 --cli-profile=profileName --project_id=value --cluster_id=value --subnet_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
