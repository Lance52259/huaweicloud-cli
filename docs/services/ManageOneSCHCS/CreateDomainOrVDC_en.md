# CreateDomainOrVDC

REST API for creating level-1 to level-5 VDCs.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.1/vdcs"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|2500 ms|
|TP99.9 request latency|5000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vdc/v3.1/vdcs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc.name
    required    string    body    Indicates the VDC name. The value of this parameter can contain 1 to 64 characters, and cannot start with a digit, op_, or shadow_. Only letters, digits, and underscores (_) are allowed.
  --vdc.upper_vdc_id
    required    string    body    Upper VDC id,A string of 1 to 36 characters that contain digits, letters, and hyphens (-).
  --vdc.admin_group
    optional    boolean    body    Whether create VDC admin group or not.
  --vdc.cloud_federation_rate
    optional    string    body    Indicates the upper limit of the cloud federation fee. Value -1 indicates no limit. Values greater than 0 indicates the specific limit. The value ranges from 0 to 999999999999.99.
  --vdc.description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets.
  --vdc.domain_description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets
  --vdc.domain_id
    optional    string    body    Tenant id,A string of 1 to 36 characters that contain digits, letters, and hyphens (-).
  --vdc.domain_name
    optional    string    body    Indicates the tenant name. The value of this parameter can contain 1 to 64 characters, and cannot start with a digit, op_, or shadow_. Only letters, digits, and underscores (_) are allowed.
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
    optional    string    body    Indicates a HUAWEI CLOUD account that contains 0 to 36 characters.
  --vdc.extra
    optional    string    body    Extended information. There are three keys: manager (manager name), phone (manager's phone number), and email (manager's email address). 
    The value is a JSON character string. Example value: "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}".
  --vdc.is_domain
    optional    boolean    body    Indicates Whether the tenant.
  --vdc.ldap_id
    optional    string    body    AD ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --vdc.mfa_status
    optional    boolean    body    Indicates Whether the user under the tenant has enabled two-factor authentication, false is not enabled by default.
  --vdc.other_cloud_federation_rate
    optional    string    body    Indicates the upper limit of the cloud federation fee of a lower-level VDC. Value -1 indicates no limit. Values greater than 0 indicates the specific limit. The value ranges from 0 to 999999999999.99.
  --vdc.processes.process_id
    optional    string    body    Indicates the approval process ID, which can contain 1 to 36 characters.
  --vdc.processes.status
    optional    string    body    Indicates the association operation. The value can be add, modify, or delete.
  --vdc.status
    optional    boolean    body    Indicates whether to enable cloud federation. Value true indicates that the cloud federation is to be enabled. Value false indicates that the cloud federation is not to be enabled.
  --vdc.tag
    optional    string    body    Tenant type.
  --vdc.tags.[N].key
    optional    string    body    tag key
  --vdc.tags.[N].value
    optional    string    body    tag value
  --vdc.third_type
    optional    string    body    Docking type, 1 represents SAML server, 2 represents LDAP server, 5 represents CAS server, 6 represents OAuth server.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateDomainOrVDC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateDomainOrVDC --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vdc": {
      "admin_group": true,
      "cloud_federation_rate": "value",
      "description": "value",
      "domain_description": "value",
      "domain_id": "value",
      "domain_name": "value",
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
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "other_cloud_federation_rate": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      },
      "status": true,
      "tag": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "third_type": "value",
      "upper_vdc_id": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateDomainOrVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "vdc": {
    "all_quotas": "1",
    "cloud_federation_rate": null,
    "create_at": 1706257731326,
    "create_user_id": "6b5f5bf831984d4da5e6967d64ca04fb",
    "create_user_name": null,
    "default_project": null,
    "default_project_name": null,
    "description": "",
    "domain_description": null,
    "domain_id": "1a66c7bcb4164c60b876e0a51f50ec67",
    "domain_name": null,
    "enabled": 1,
    "enterprise_detail": null,
    "enterprise_id": null,
    "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
    "id": "c5d78689-2355-4b17-9ccb-a43d9d88bca6",
    "is_domain": false,
    "ldap_id": null,
    "level": 4,
    "mfa_status": false,
    "name": "test_fanhuizhi",
    "processes": null,
    "regions": [],
    "status": false,
    "tag": "vdc",
    "third_type": "0",
    "upper_vdc_id": "ecbfbe46-d14b-4ef3-a045-1b85af3b36a6"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
