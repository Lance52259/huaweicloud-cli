# ListCertificates

This API is used by an application to obtain the device CA certificate list from the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/certificates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    Instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain the SP user token.
  --Stage-Auth-Token
    optional    string    header    Stage user token, which is provided only for the IoT Stage service.
  --app_id
    optional    string    query    Resource space ID. This parameter is optional. If you have multiple resource spaces, you can specify this parameter to query certificates in the specified resource space. If this parameter is not carried, certificates in all resource spaces are queried.
  --limit
    optional    integer    query    Number of records to be displayed on each page. The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
  --offset
    optional    integer    query    If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListCertificates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListCertificates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificates.[N].certificate_id
    string    Unique CA certificate ID, allocated by the platform when the certificate is uploaded.
  certificates.[N].cn_name
    string    CN of the CA certificate.
  certificates.[N].owner
    string    Owner of the CA certificate.
  certificates.[N].status
    boolean    Verification status of the CA certificate. **true** indicates that the certificate has been verified and can be used for device access authentication. **false** indicates that the certificate does not pass the verification.
  certificates.[N].verify_code
    string    Verification code of the CA certificate.
  certificates.[N].provision_enable
    boolean    Indicates whether to enable the provisioning-templates capability. The value true indicates that the function must be used with the provisioning-templates. **true** enable provisioning-templates, **false** disable provisioning-templates.
  certificates.[N].template_id
    string    The id of provisioning-templates associated with the CA certificate.
  certificates.[N].ocsp_enable
    boolean    Whether to enable OCSP validation for device certificates under this CA certificate. When set to true and the device certificate information includes an OCSP URL, the platform will verify the certificate status. If the certificate status is revoked, the platform will reject the device connection. true: Enable, false: Disable.
  certificates.[N].ocsp_server_ca_id
    string    OCSP server-side CA certificate ID, configured only when SSL is enabled on the OCSP server. The platform uses this CA certificate to authenticate the OCSP server.
  certificates.[N].ocsp_ssl_enable
    boolean    Whether the OCSP server has SSL encryption enabled, and if enabled, the OCSP server CA certificate must be configured.
  certificates.[N].create_date
    string    Time when the certificate was created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  certificates.[N].effective_date
    string    Time when the CA certificate starts to take effect. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  certificates.[N].expiry_date
    string    Time when CA certificate expires. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificates": [
    {
      "certificate_id": "string",
      "cn_name": "string",
      "create_date": "20191212T121212Z",
      "effective_date": "20191212T121212Z",
      "expiry_date": "20221212T121212Z",
      "owner": "string",
      "provision_enable": true,
      "status": true,
      "template_id": "61c970ce2d63eb6ee655dbf0",
      "verify_code": "string"
    }
  ],
  "page": {
    "count": 100,
    "marker": "5c8f3d2d3df1f10d803adbda"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
