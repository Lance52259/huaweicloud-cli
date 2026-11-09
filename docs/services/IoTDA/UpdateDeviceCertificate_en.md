# UpdateDeviceCertificate

This API is used by an application to update the status of a device certificate on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/device-certificates/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to check the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0121.html)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain.
  --certificate_id
    required    string    path    **Parameter description**: a unique ID that identifies a device certificate. The ID is allocated by the platform when the device certificate is registered.
  --status
    required    string    body    **Parameter description**: device certificate status.
    - **ACTIVE** (default)
    - **INACTIVE**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA UpdateDeviceCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UpdateDeviceCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "status": "ACTIVE"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA UpdateDeviceCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificate_id
    string    **Parameter description**: a unique ID that identifies a device certificate.
  common_name
    string    **Parameter description**: common name of the device certificate.
  expiry_date
    string    **Parameter description**: expiration time of the device certificate.
  fingerprint
    string    **Parameter description**: SHA-256 fingerprint of the device certificate.
  status
    string    **Parameter description**: device certificate status.
    - **ACTIVE** (default)
    - **INACTIVE**
  certificate_pem
    string    **Parameter description**: content of the device certificate in PEM format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_id": "75a0c144-7c3c-4dac-9fd6-8c63dd9e969d",
  "certificate_pem": "-----BEGIN CERTIFICATE-----****-----END CERTIFICATE-----",
  "common_name": "iot_device",
  "expiry_date": "20230810T070547Z",
  "fingerprint": "4838A6CCBC582DC22647005FBDFB2B110632DDDA5FCFB55B3307C122EFC2D1BA",
  "status": "ACTIVE"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
