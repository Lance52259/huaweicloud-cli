# ShowRolePolicy

get policy detail.

call the sample for curl:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X GET https:/ip:port/v3.0/rest/vdc/OS-ROLE/roles/{id}
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/OS-ROLE/roles/{{role_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --role_id
    required    string    path    role id
```

## Examples

```bash
hcloud ManageOneSCHCS ShowRolePolicy --cli-profile=profileName --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "role": {
    "app_name": "SC",
    "catalog": null,
    "cloud_platform": null,
    "description": "",
    "description_cn": null,
    "display_name": "aa",
    "domain_id": "ad1899fdf8b44a56a6ca3ed671f61b0a",
    "domain_name": "Zglvdc",
    "flag": null,
    "id": "9aba112969514115895ef535c515811a",
    "name": null,
    "policy": {
      "Depends": [],
      "Statement": [
        {
          "Action": [
            "moscapp:operation:console",
            "moscapp:operation-metering-report:console",
            "moscapp:operation-metering-report:action",
            "moscapp:operation-metering-tenant-report:get"
          ],
          "Effect": "Allow",
          "Resource": null
        }
      ],
      "Version": "1.1"
    },
    "tag": "all",
    "type": "AX"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
