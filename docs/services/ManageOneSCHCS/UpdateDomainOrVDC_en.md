# UpdateDomainOrVDC

Update VDC information.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.1/vdcs/{vdc_id}"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.1/vdcs/{{vdc_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --vdc.cloud_federation_rate
    optional    string    body    ndicates the upper limit of the cloud federation fee. Value -1 indicates no limit. Values greater than 0 indicates the specific limit. The value ranges from 0 to 999999999999.99.
  --vdc.description
    optional    string    body    Indicates the description. The value can contain 0 to 255 characters excluding angle brackets (<>).
  --vdc.enterprise_detail.domain
    optional    string    body    Indicates the HUAWEI CLOUD domain name that contains 0 to 255 characters.
  --vdc.enterprise_detail.domainId
    optional    string    body    Indicates the HUAWEI CLOUD domain ID that contains 0 to 36 characters.
  --vdc.enterprise_detail.identityProviderDesc
    optional    string    body    Indicates the cloud federation description that contains 0 to 255 characters.
  --vdc.enterprise_detail.identityProviderId
    optional    string    body    Indicates the cloud federation name that contains 0 to 255 characters.
  --vdc.enterprise_detail.type
    optional    string    body    Indicates the HUAWEI CLOUD type that contains 0 to 36 characters.
  --vdc.enterprise_detail.url
    optional    string    body    Indicates the HUAWEI CLOUD URL that contains 0 to 2048 characters.
  --vdc.enterprise_detail.userName
    optional    string    body    Indicates the HUAWEI CLOUD user that contains 0 to 64 characters.
  --vdc.enterprise_id
    optional    string    body    Indicates a HUAWEI CLOUD account, which can contain 0 to 255 characters.
  --vdc.extra
    optional    string    body    Expansion information. Includes manager,phone and email. manager indicates business director, phone indicates business director's phone number, email indicates business director's email, which can contain 0 to 1024 characters.
  --vdc.is_domain
    optional    boolean    body    Indicates whether to the tenant is domain or vdc.
  --vdc.is_modify_domain_sync
    optional    boolean    body    Indicates whether to modify the tenant information synchronously. Only First-level VDC supported.
  --vdc.ldap_id
    optional    string    body    AD ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --vdc.mfa_status
    optional    boolean    body    Indicates Whether the user under the tenant has enabled two-factor authentication, false is not enabled by default.
  --vdc.name
    optional    string    body    Indicates the VDC name. The value of this parameter can contain 1 to 64 characters, and cannot start with a digit, op_, or shadow_. Only letters (case-insensitive), digits, and underscores (_) are allowed. This parameter is mandatory during VDC creation.
  --vdc.other_cloud_federation_rate
    optional    string    body    Indicates the upper limit of the cloud federation fee of a lower-level VDC. Value -1 indicates no limit. Values greater than 0 indicates the specific limit. The value ranges from 0 to 999999999999.99.
  --vdc.processes.process_id
    optional    string    body    Indicates the approval process ID, which can contain 1 to 36 characters.
  --vdc.processes.status
    optional    string    body    Indicates the association operation. The value can be add, modify, or delete.
  --vdc.status
    optional    boolean    body    Indicates whether to enable cloud federation. Value true indicates that the cloud federation is to be enabled. Value false indicates that the cloud federation is not to be enabled.
  --vdc.third_type
    optional    string    body    Docking type, 1 represents SAML server, 2 represents LDAP server, 5 represents CAS server, 6 represents OAuth server.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateDomainOrVDC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateDomainOrVDC --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vdc": {
      "cloud_federation_rate": "value",
      "description": "value",
      "enterprise_detail": {
        "domain": "value",
        "domainId": "value",
        "identityProviderDesc": "value",
        "identityProviderId": "value",
        "type": "value",
        "url": "value",
        "userName": "value"
      },
      "enterprise_id": "value",
      "extra": "value",
      "is_domain": true,
      "is_modify_domain_sync": true,
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "other_cloud_federation_rate": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      },
      "status": true,
      "third_type": "value"
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateDomainOrVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "vdc": {
    "description": "321",
    "domain_id": "6e7b5580647e47349d21c089b95354f9",
    "id": "be6d9587-d435-4045-a36a-faf729bad4bb",
    "level": 1,
    "name": "vdcv31_1",
    "upper_vdc_id": "0"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
