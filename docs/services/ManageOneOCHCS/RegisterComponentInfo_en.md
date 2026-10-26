# RegisterComponentInfo

Register component information.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/unify-cert/components`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --certs.[N].certFormat
    required    string    body    Indicates the certificate format.
  --certs.[N].certName
    required    string    body    Indicates the certificate name, that is, scenario name.
  --certs.[N].certType
    required    integer    body    Indicates the certificate type.
  --certs.[N].keyAlgorithm
    required    string    body    Indicates the algorithm for generating a key pair.
  --certs.[N].serviceName
    required    string    body    Indicates the component name.
  --region
    required    string    body    Indicates the name of the region that a component belongs to.
  --serviceName
    required    string    body    Indicates the component name.
  --certs.[N].belongCAId
    optional    integer    body    Indicates the ID of the CA to which the certificate belongs.
  --certs.[N].belongCAName
    optional    string    body    Indicates the name of the CA to which the certificate belongs.
  --certs.[N].caType
    optional    integer    body    Certificate type: 0 is international certificate， 1 is state secret certificate. The default value is 0.
  --certs.[N].certAlias
    optional    string    body    Indicates the certificate name.
  --certs.[N].certAliasEn
    optional    string    body    Indicates the certificate name.
  --certs.[N].certChain
    optional    string    body    cert chain
  --certs.[N].certContent
    optional    string    body    cert content
  --certs.[N].certId
    optional    integer    body    Indicates the certificate ID.
  --certs.[N].certIdSop
    optional    string    body    Indicates the cloudsop certificate ID.
  --certs.[N].certInstanceId
    optional    string    body    Cert Id uuid
  --certs.[N].certUsage
    optional    string    body    SIGNATURE: state secret signing certificate, ENCRYPTION: state secret encryption certificate, COMMON: international certificate. The default value is international certificate.
  --certs.[N].clusterId
    optional    string    body    cdk cluster id
  --certs.[N].componentDescribe
    optional    string    body    Indicates the component description.
  --certs.[N].dependCertFormat
    optional    string    body    Indicates the format of the certificate of the server to which the client belongs
  --certs.[N].dependCertId
    optional    integer    body    Indicates the ID of the certificate of the server to which the client belongs.
  --certs.[N].dependCertName
    optional    string    body    Indicates the name of the certificate of the server to which the client belongs.
  --certs.[N].dependComponentId
    optional    integer    body    Indicates the ID of the server component to which the client belongs.
  --certs.[N].dependServiceName
    optional    string    body    Indicates the name of the server component to which the client belongs.
  --certs.[N].dependType
    optional    string    body    Indicates the dependency type.
  --certs.[N].description
    optional    string    body    Indicates the certificate description.
  --certs.[N].domains.[N]
    optional    array<string>    body    -
  --certs.[N].extendMap.{*}
    optional    string    body    extend interface
  --certs.[N].interlockCertList.[N].interlockCertName
    optional    string    body    Indicates the certificate name consisting of linked certificates.
  --certs.[N].interlockCertList.[N].interlockServiceName
    optional    string    body    Indicates the component name consisting of linked certificates.
  --certs.[N].interlockCertStrings
    optional    string    body    Indicates the certificate chain consisting of linked certificates.
  --certs.[N].keySize
    optional    integer    body    Indicates the length of the generated key pair.
  --certs.[N].microServiceName
    optional    string    body    Indicates the component name.
  --certs.[N].namespace
    optional    string    body    cdk namespace
  --certs.[N].notAfter
    optional    string    body    Indicates the end time when the certificate.
  --certs.[N].notBefore
    optional    string    body    Indicates the start time when the certificate.
  --certs.[N].prefabricateCert
    optional    boolean    body    is prefabricate cert
  --certs.[N].priKey
    optional    string    body    private key content
  --certs.[N].regionId
    optional    integer    body    Indicates the region ID.
  --certs.[N].regionName
    optional    string    body    Indicates the region name.
  --certs.[N].relatedComponents.[N]
    optional    array<object>    body    Indicates the associated client component.
  --certs.[N].secretName
    optional    string    body    cdk cert secret name
  --certs.[N].serviceId
    optional    integer    body    Indicates the component ID.
  --certs.[N].smCertList.[N]
    optional    array<object>    body    State secret double certificate.
  --certs.[N].strExtentions
    optional    string    body    Indicates the extended item.
  --certs.[N].subjectName
    optional    string    body    Indicates the certificate subject information.
  --certs.[N].supportCA.[N]
    optional    array<string>    body    Indicates the CA list.
  --certs.[N].supportHotUpgrade
    optional    boolean    body    cdk support hot upgrade
  --certs.[N].supportSM
    optional    boolean    body    Whether the certificate supports state secret.
  --certs.[N].supportUpdates
    optional    boolean    body    support update
  --certs.[N].updateCertId
    optional    integer    body    Indicates the ID of the old certificate.
  --certs.[N].updateDetail
    optional    string    body    Indicates the certificate update detail.
  --certs.[N].updateProgress
    optional    integer    body    Indicates the certificate update progress.
  --certs.[N].updateStatus
    optional    string    body    Indicates the certificate update status.
  --certs.[N].updateTime
    optional    string    body    Indicates the certificate update time.
  --certs.[N].updateType
    optional    integer    body    Update type: 0 default by api,1 service deploy by cac,2 service deploy by cdk
  --certs.[N].usage
    optional    string    body    cert usage
  --certs.[N].use
    optional    string    body    Indicates the certificate usage.
  --certs.[N].version
    optional    integer    body    Indicates the certificate version.
  --componentDescribe
    optional    string    body    Indicates the component description.
  --componentId
    optional    integer    body    Indicates the component ID.
  --dateTime
    optional    string    body    Indicates the current time.
  --isPreset
    optional    boolean    body    is preseted
  --microServiceName
    optional    string    body    Indicates the component name.
  --regionId
    optional    integer    body    Indicates the ID of the region that a component belongs to.
  --serviceId
    optional    string    body    Service id.
  --serviceUrl.{*}
    optional    string    body    Indicates the interface URL of a component.
  --serviceUrlStr
    optional    string    body    Indicates the interface address string of a component
  --updateType
    optional    integer    body    Update Type: 0 default type by api; 1 service deploy by cac; 2 service deploy by cdk
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RegisterComponentInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterComponentInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certs": [
      {
        "belongCAId": 1,
        "belongCAName": "value",
        "caType": 1,
        "certAlias": "value",
        "certAliasEn": "value",
        "certChain": "value",
        "certContent": "value",
        "certFormat": "value",
        "certId": 1,
        "certIdSop": "value",
        "certInstanceId": "value",
        "certName": "value",
        "certType": 1,
        "certUsage": "value",
        "clusterId": "value",
        "componentDescribe": "value",
        "dependCertFormat": "value",
        "dependCertId": 1,
        "dependCertName": "value",
        "dependComponentId": 1,
        "dependServiceName": "value",
        "dependType": "value",
        "description": "value",
        "domains": [
          {}
        ],
        "extendMap": {
          "{*}": "value"
        },
        "interlockCertList": [
          {
            "interlockCertName": "value",
            "interlockServiceName": "value"
          }
        ],
        "interlockCertStrings": "value",
        "keyAlgorithm": "value",
        "keySize": 1,
        "microServiceName": "value",
        "namespace": "value",
        "notAfter": "value",
        "notBefore": "value",
        "prefabricateCert": true,
        "priKey": "value",
        "regionId": 1,
        "regionName": "value",
        "relatedComponents": [
          {}
        ],
        "secretName": "value",
        "serviceId": 1,
        "serviceName": "value",
        "smCertList": [
          {}
        ],
        "strExtentions": "value",
        "subjectName": "value",
        "supportCA": [
          {}
        ],
        "supportHotUpgrade": true,
        "supportSM": true,
        "supportUpdates": true,
        "updateCertId": 1,
        "updateDetail": "value",
        "updateProgress": 1,
        "updateStatus": "value",
        "updateTime": "value",
        "updateType": 1,
        "usage": "value",
        "use": "value",
        "version": 1
      }
    ],
    "componentDescribe": "value",
    "componentId": 1,
    "dateTime": "value",
    "isPreset": true,
    "microServiceName": "value",
    "region": "value",
    "regionId": 1,
    "serviceId": "value",
    "serviceName": "value",
    "serviceUrl": {
      "{*}": "value"
    },
    "serviceUrlStr": "value",
    "updateType": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RegisterComponentInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errorMsg": "success",
  "resultCode": "00000000"
}
```

## Common Error Codes

No built-in error code data for this service.
