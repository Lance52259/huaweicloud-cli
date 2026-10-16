# UpdateAgencyUserRoles

Update permissions of agent maintenance relationships for agent administrators. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23/roles"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|15 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/agencies/users/{{user_id}}/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --update_all_trust_domain
    required    boolean    body    Indicates whether to authorize all managed tenants.
  --add_roles.[N].inherit
    optional    boolean    body    Whether to inherit permissions.
  --add_roles.[N].role_id
    optional    string    body    Role ID.
  --add_roles.[N].target_ids.[N]
    optional    array<string>    body    Authorization object ID.
  --del_roles.[N].inherit
    optional    boolean    body    Whether to inherit permissions.
  --del_roles.[N].role_id
    optional    string    body    Role ID.
  --del_roles.[N].target_ids.[N]
    optional    array<string>    body    Authorization object ID.
  --type
    optional    string    body    Authorization type. The resource parameter must be transferred when the EPS is authorized.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "add_roles": [
      {
        "inherit": true,
        "role_id": "value",
        "target_ids": [
          {}
        ]
      }
    ],
    "del_roles": [
      {
        "inherit": true,
        "role_id": "value",
        "target_ids": [
          {}
        ]
      }
    ],
    "type": "value",
    "update_all_trust_domain": true
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
