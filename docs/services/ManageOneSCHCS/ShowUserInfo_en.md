# ShowUserInfo

'Querying User Details.'

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET  "https://ip:port/rest/vdc/v3.2/users/{user_id}"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.2/users/{{user_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    Indicates the user ID.
  --is_public_cloud
    optional    boolean    query    whether contain public cloud information or not
  --is_query_agencies
    optional    boolean    query    whether query the agency associated with a user. effective when the user is associated with an agency.
  --is_query_certificate
    optional    boolean    query    whether query user certificate or not.
  --is_query_projects
    optional    boolean    query    whether query projects or not. Effective when the visited user is a agent user
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ShowUserInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ShowUserInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "is_public_cloud": true,
    "is_query_agencies": true,
    "is_query_certificate": true,
    "is_query_projects": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ShowUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "federation_regions": [
    {
      "region_id": "xxx",
      "region_name": "{\"en_us\":\"xxx\",\"zh_cn\":\"xxx\"}",
      "system": "HCSO",
      "url": "xxxxx"
    }
  ],
  "user": {
    "access_mode": "0",
    "auth_type": "0",
    "certificate_info": {
      "signature_cert_sn": "xxx",
      "ukey_sn": "xxx"
    },
    "create_at": 0,
    "description": null,
    "display_name": "",
    "domain_id": "xxx",
    "domain_name": "xxx",
    "enabled": true,
    "group_count": null,
    "id": "xxx",
    "ldap_id": null,
    "level": "1",
    "login_at": 0,
    "name": "xxx",
    "preseted": false,
    "projects": [
      {
        "description": null,
        "iam_project_name": "xxx",
        "id": "0e28d07b3576424797125d0aa6822d83",
        "name": "xxx",
        "region_id": "cn-region-xxx"
      }
    ],
    "tag": "all",
    "tags": [
      {
        "key": "key001",
        "value": "value001"
      }
    ],
    "top_vdc_id": "xxx",
    "trust_domain_list": [
      {
        "agency_id": "0e28d07b3576424797125d0aa6822d83",
        "agency_name": "agencyName",
        "domain_id": "bad01262b07648efa0a1975393f018f0",
        "domain_name": "domainName"
      }
    ],
    "user_type": null,
    "vdc_id": "xxx",
    "vdc_name": "xxx"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
