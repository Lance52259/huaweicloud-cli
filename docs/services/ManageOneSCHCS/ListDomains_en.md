# ListDomains

Querying the Tenant List. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://{endpoint}/rest/vdc/v3.0/domains"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/domains`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --auth_type
    optional    string    query    Tenant authentication type. 0 indicates local authentication. 1 indicates SAML authentication. 2 indicates LDAP authentication. 5 indicates CAS authentication. 6 indicates OAuth authentication.
  --domain_id
    optional    string    query    Domain Id
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 0 to 1000. The default value is 1000.
  --mfa_status
    optional    string    query    MFA Status
  --name
    optional    string    query    Tenant Name
  --sort_dir
    optional    string    query    Ascending or descending order. desc indicates the descending order. asc indicates the ascending order.
  --sort_key
    optional    string    query    Sorting field. The default value is create_at. Can also be sorted by name or modify_at.
  --start
    optional    integer    query    Start position of pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --tag_key
    optional    string    query    Tag Key
  --tag_value
    optional    string    query    Tag Value
  --type
    optional    string    query    Tenant Type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListDomains --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListDomains --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "auth_type": "value",
    "domain_id": "value",
    "limit": 1,
    "mfa_status": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "tag_key": "value",
    "tag_value": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domains": [
    {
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
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
