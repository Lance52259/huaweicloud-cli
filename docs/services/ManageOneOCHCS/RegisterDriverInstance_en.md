# RegisterDriverInstance

Register driver instances interface for drivers.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/ies/driverrouter/v1/drivers/instance`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    Indicates the driver name.
  --product
    required    string    body    Indicates the product name.
  --serviceUrl.[N]
    required    array<string>    body    Indicates the driver's cloud service capabilities.
  --type
    required    string    body    Indicates the driver type.
  --typeId
    required    string    body    Indicates the driver type ID.
  --urlPrefix
    required    string    body    Indicates the prefix of the driver URL.
  --vendor
    required    string    body    Indicates the vendor.
  --version
    required    string    body    Indicates the version.
  --autoSwitchMasterSlaveStatusStrategy.retryFrequency
    optional    integer    body    Indicates the retry times after the connectivity test fails.
  --autoSwitchMasterSlaveStatusStrategy.retryInterval
    optional    integer    body    Indicates the retry interval of connectivity tests.
  --connectorProtocol
    optional    string    body    Indicates the protocol of the connector to be depended on.
  --dependencyConnectorTypeId
    optional    string    body    Indicates the ID of the connector to be depended on.
  --dependencyEnableTypeId.[N]
    optional    array<string>    body    Indicates the ID of the driver to be depended on.
  --deployType
    optional    string    body    Indicates the deployment mode of the driver.
  --description
    optional    string    body    Indicates the driver description.
  --instanceIp
    optional    string    body    Indicates the IP address of the driver instance.
  --instancePort
    optional    string    body    Indicates the port of the driver instance.
  --protocol
    optional    string    body    Indicates the protocol in use.
  --regionId
    optional    string    body    Indicates the ID of the region containing the driver.
  --regionName
    optional    string    body    Indicates the name of the region containing the driver.
```

## Examples

1. Run `hcloud ManageOneOCHCS RegisterDriverInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterDriverInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "autoSwitchMasterSlaveStatusStrategy": {
      "retryFrequency": 1,
      "retryInterval": 1
    },
    "connectorProtocol": "value",
    "dependencyConnectorTypeId": "value",
    "dependencyEnableTypeId": [
      {}
    ],
    "deployType": "value",
    "description": "value",
    "instanceIp": "value",
    "instancePort": "value",
    "name": "value",
    "product": "value",
    "protocol": "value",
    "regionId": "value",
    "regionName": "value",
    "serviceUrl": [
      {}
    ],
    "type": "value",
    "typeId": "value",
    "urlPrefix": "value",
    "vendor": "value",
    "version": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterDriverInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorMsg": null,
  "retCode": "00000000"
}
```

## Common Error Codes

No built-in error code data for this service.
