# CreateDomainConfiguration

This API is used by an application to add a domain configuration (one at most) to the platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/domain-configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    **Parameter description**: SP user token. Obtain it by calling the IoBPS service.
  --access_protocol
    required    string    body    **Parameter description**: access protocol. Currently, only MQTTS device access is supported.
  --domain_name
    required    string    body    **Parameter description**: custom domain name.
  --server_certificate_id
    required    string    body    **Parameter description**: custom server certificate ID.
  --server_certificate_config.ocsp_server_ca_id
    optional    string    body    ID of the CA certificate on the OCSP server. This parameter can be set only when the OCSP server uses HTTPS.
  --server_certificate_config.ocsp_ssl_enable
    optional    boolean    body    Whether SSL is enabled for accessing the OCSP server.
  --server_certificate_config.ocsp_stapling_enable
    optional    boolean    body    Whether to enable OCSP stapling on the server.
```

## Examples

1. Run `hcloud IoTDA CreateDomainConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateDomainConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_protocol": "value",
    "domain_name": "value",
    "server_certificate_config": {
      "ocsp_server_ca_id": "value",
      "ocsp_ssl_enable": true,
      "ocsp_stapling_enable": true
    },
    "server_certificate_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA CreateDomainConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  configuration_id
    string    Unique ID of the domain configuration.
  domain_name
    string    **Parameter description**: custom domain name.
  access_protocol
    string    **Parameter description**: application protocol scenario. Currently, only MQTTS device access is supported.
  server_certificate_id
    string    **Parameter description**: custom server certificate ID.
  server_certificate_config.ocsp_stapling_enable
    boolean    Whether to enable OCSP stapling on the server.
  server_certificate_config.ocsp_server_ca_id
    string    ID of the CA certificate on the OCSP server. This parameter can be set only when the OCSP server uses HTTPS.
  server_certificate_config.ocsp_ssl_enable
    boolean    Whether SSL is enabled for accessing the OCSP server.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_protocol": "Device-MQTTS",
  "configuration_id": "5c90fa7d3c4e4405e8525079",
  "domain_name": "iotda-device.cn-north-4.myhuaweicloud.com",
  "server_certificate_config": {
    "ocsp_server_ca_id": "5c90fa7d3c4e4405e8525079",
    "ocsp_ssl_enable": true,
    "ocsp_stapling_enable": false
  },
  "server_certificate_id": "5c90fa7d3c4e4405e8525079"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
