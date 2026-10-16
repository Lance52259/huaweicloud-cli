# ListTenantService

Querying services that VDC does not use.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://accessip:port/rest/vdc/v3.1/vdcs/{vdc_id}/services"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|210 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/services`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID,a string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --exact
    optional    boolean    query    exact used for exact search. The value can be false or true (default).
```

## Examples

```bash
hcloud ManageOneSCHCS ListTenantService --cli-profile=profileName --vdc_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "related": {
    "regions": []
  },
  "unrelated": {
    "regions": [
      {
        "regionId": "cn-global-1",
        "services": [
          {
            "active": true,
            "catalog": "Computing",
            "catalogCss": "Computing",
            "catalogOrder": 1,
            "created": "2019-01-09 16:38:44",
            "defaultOpen": false,
            "description": "Elastic,scalable computing servers",
            "domainType": "BR",
            "endpoint": "https://127.0.0.1:31943/moecswebsite/#/ecs/manager/ecsList",
            "endpointScope": "global",
            "id": "nfviecs",
            "lastModified": "2019-01-09 16:38:44",
            "links": null,
            "name": "Elastic Cloud Server",
            "nonsupportRegion": "",
            "regionId": "cn-global-1",
            "seqId": 39,
            "serviceCss": "ecs",
            "serviceOrder": 70,
            "shortName": "ECS",
            "version": "1.0"
          }
        ]
      }
    ]
  }
}
```

## Common Error Codes

No built-in error code data for this service.
