# ListAutopilotCharts

This API is used to obtain a chart list.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v2/charts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCE ListAutopilotCharts/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    **Definition**
    Chart ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].name
    string    **Definition**
    Chart name
    **Constraints**
    A maximum of 64 characters are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  [N].values
    string    **Definition**
    Chart value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].translate
    string    **Definition**
    Chart translation resources
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].instruction
    string    **Definition**
    Chart introduction
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].version
    string    **Definition**
    Chart version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].description
    string    **Definition**
    Chart description
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].source
    string    **Definition**
    Chart source
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].icon_url
    string    **Definition**
    URL to the chart icon
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].public
    boolean    **Definition**
    Whether the chart is public
    **Constraints**
    N/A
    **Range**
    - **true**: The chart is public.
    - **false** : The chart is not public.
    
    **Default Value**
    false
  [N].chart_url
    string    **Definition**
    URL to the chart
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].create_at
    string    **Definition**
    Creation time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  [N].update_at
    string    **Definition**
    Update time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "chart_url": "magento-mysql-1.0.0.tgz",
    "create_at": "2021-08-20T08:00:29Z",
    "description": "chart description",
    "icon_url": "https://example.com/magento-stack-110x117.png",
    "id": "1abd3bd6-0258-11ec-b8b0-0255ac100b05",
    "instruction": "",
    "name": "magento-mysql",
    "public": false,
    "source": "",
    "translate": "",
    "update_at": "2021-08-20T08:00:29Z",
    "values": "",
    "version": "1.0.0"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
