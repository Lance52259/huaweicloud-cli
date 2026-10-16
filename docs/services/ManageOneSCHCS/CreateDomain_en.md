# CreateDomain

Creating a Tenant. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/domains"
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
- Request: `POST /rest/vdc/v3.0/domains`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain.name
    required    string    body    Indicates the domain name. The value of this parameter can contain 1 to 64 characters, and cannot start with a digit, op_, or shadow_. Only letters, digits, and special characters(!@$^-_=+[{}]:,./?~#*;|) are allowed.
  --domain.description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets.
  --domain.extra.manager
    optional    string    body    Business director.
  --domain.ldap_id
    optional    string    body    Identity provider ID. This parameter is mandatory when third_type is not 0.
  --domain.mfa_status
    optional    boolean    body    Tenant MFA status. true indicates enable, false indicates disable.
  --domain.tags.[N].key
    optional    string    body    tag key
  --domain.tags.[N].value
    optional    string    body    tag value
  --domain.third_type
    optional    string    body    Tenant authentication type. 0 indicates local authentication. 1 indicates SAML authentication. 2 indicates LDAP authentication. 5 indicates CAS authentication. 6 indicates OAuth authentication.
  --domain.type
    optional    string    body    Tenant authentication type. 0 indicates local authentication. 1 indicates SAML authentication. 2 indicates LDAP authentication. 5 indicates CAS authentication. 6 indicates OAuth authentication.
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateDomain --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "third_type": "value",
      "type": "value"
    }
  }
}
```

```bash
hcloud ManageOneSCHCS CreateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "domain": {
    "create_at": "2023-10-25T15:30:00Z",
    "create_user": "admin",
    "description": "This is a test tenant.",
    "extra": {
      "manager": "xxx"
    },
    "id": "e19554e8fe4d426f9fd4566e07bceb70",
    "ldap_id": "",
    "mfa_status": false,
    "name": "example_tenant",
    "status": "0",
    "tags": [
      {
        "name": "tag1"
      }
    ],
    "third_type": "0",
    "type": "DEFAULT",
    "update_at": "2023-10-25T15:30:00Z",
    "update_user": "admin"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
