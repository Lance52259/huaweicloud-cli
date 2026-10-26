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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
