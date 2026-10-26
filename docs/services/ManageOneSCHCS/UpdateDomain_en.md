# UpdateDomain

Modifying a Tenant. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/domains/85251d1f2ced4bda8d84ca62eeb2bbb0"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/domains/{{domain_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain Id
  --domain.description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets.
  --domain.extra.manager
    optional    string    body    Business director.
  --domain.ldap_id
    optional    string    body    Identity provider ID. This parameter is mandatory when third_type is not 0.
  --domain.mfa_status
    optional    boolean    body    Tenant MFA status. true indicates enable, false indicates disable.
  --domain.name
    optional    string    body    Indicates the domain name. The value of this parameter can contain 1 to 64 characters, and cannot start with a digit, op_, or shadow_. Only letters, digits, and special characters(!@$^-_=+[{}]:,./?~#*;|) are allowed.
  --domain.third_type
    optional    string    body    Tenant authentication type. 0 indicates local authentication. 1 indicates SAML authentication. 2 indicates LDAP authentication. 5 indicates CAS authentication. 6 indicates OAuth authentication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateDomain --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain": {
      "description": "value",
      "extra": {
        "manager": "value"
      },
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "third_type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
