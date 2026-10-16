# BatchChangeNodeToPeriod

This API is used to change the billing mode of a node from pay-per-use to yearly/monthly.
>The URL for cluster management is in the format of **https://Endpoint/uri**, in which *uri* indicates the resource path, that is, the path for API access. 
>To change the billing mode of a node in a pay-per-use node pool to yearly/monthly, you need to upgrade the cluster to v1.19.16-r40, v1.21.11-r0, v1.23.9-r0, v1.25.4-r0, or later.
>After a node in a pay-per-use node pool is changed to a yearly/monthly node, the node does not support auto scale-in.
>The billing mode of resources (EIPs) associated with the pay-per-use node may not be changed synchronously. For details, see [Pay-per-Use to Yearly/Monthly](https://support.huaweicloud.com/en-us/price-ecs/ecs_billing_5002.html).


- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/toperiod`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --nodeList.[N]
    required    array<string>    body    **Definition**：
    List of CCE node IDs that need to have their billing mode changed from pay-per-use to yearly/monthly. The following is an example:
    ```
    "nodeList": ["xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"]
    ```
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
  --periodOrderParam.periodNum
    required    integer    body    **Definition**：
    The duration of the yearly/monthly subscription. The supported duration varies depending on the region and product specifications. In most regions, the supported duration ranges from 1 to 9 months or from 1 to 3 years. The actual supported duration is subject to the response returned by the API.
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
  --periodOrderParam.periodType
    required    string    body    **Definition**：
    Billing cycle unit
    **Constraints**：
    N/A
    **Range**：
    - "month": monthly 
    - "year": yearly
    **Default Value**：
    N/A
  --apiVersion
    optional    string    body    **Definition**：
    API version
    **Constraints**：
    The value cannot be changed.
    **Range**：
    N/A
    **Default Value**：
    v3
  --includeResources.[N]
    optional    array<string>    body    **Definition**：
    List of resource types that need to have their billing mode changed to yearly/monthly. The following is an example:
    ```
    "includeResources": ["eip"]
    ```
    **Constraints**：
    Only EIPs are supported.
    **Range**：
    - "eip": elastic IP address
    **Default Value**：
    N/A
  --kind
    optional    string    body    **Definition**：
    API type
    **Constraints**：
    The value cannot be changed. 
    **Range**：
    N/A
    **Default Value**：
    Node
  --periodOrderParam.isAutoPay
    optional    boolean    body    **Definition**：
    Whether to automatically pay for an order
    **Constraints**：
    N/A
    **Range**：
    - true: The order will be automatically paid.
    - false: The order will be manually paid.
    **Default Value**：
    false
  --periodOrderParam.isAutoRenew
    optional    boolean    body    **Definition**：
    Whether to enable auto renewal
    **Constraints**：
    N/A
    **Range**：
    - true: Auto renewal is enabled.
    - false: Auto renewal is not enabled.
    **Default Value**：
    false
```

## Examples

1. Run `hcloud CCE BatchChangeNodeToPeriod/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE BatchChangeNodeToPeriod/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apiVersion": "value",
    "includeResources": [
      {}
    ],
    "kind": "value",
    "nodeList": [
      {}
    ],
    "periodOrderParam": {
      "isAutoPay": true,
      "isAutoRenew": true,
      "periodNum": 1,
      "periodType": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE BatchChangeNodeToPeriod/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  orderId
    string    **Definition**：
    Order ID returned after an order is submitted
    **Constraints**：
    N/A
    **Range**：
    N/A
    **Default Value**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderId": "CS260XXXXX1B3NPG"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
