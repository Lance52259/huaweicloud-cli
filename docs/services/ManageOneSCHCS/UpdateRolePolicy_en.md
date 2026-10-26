# UpdateRolePolicy

Modify policy.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https:/ip:port/rest/vdc/v3.0/OS-ROLE/roles/{id}"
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
- Request: `PUT /rest/vdc/v3.0/OS-ROLE/roles/{{role_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --role_id
    required    string    path    role id
  --domain_id
    optional    string    body    Indicates the domain ID.This parameter is mandatory when you create a policy.
  --role.app_name
    optional    string    body    Source system. The value can be OC, SC, or OCC.
  --role.description
    optional    string    body    Role description.
  --role.description_cn
    optional    string    body    Chinese description of role.
  --role.display_name
    optional    string    body    Role name.
  --role.id
    optional    string    body    Role ID.
  --role.native_id
    optional    string    body    Native ID of a role.
  --role.policy.Depends.[N].Catalog
    optional    string    body    Third party role catalog.
  --role.policy.Depends.[N].Display_name
    optional    string    body    Role name.
  --role.policy.Statement.[N].Action.[N]
    optional    array<string>    body    Specify action.
  --role.policy.Statement.[N].Effect
    optional    string    body    policy effect.
  --role.policy.Statement.[N].Resource
    optional    object    body    Resources specified. The List and Map types are supported.
  --role.policy.Version
    optional    string    body    version info.
  --role.tag
    optional    string    body    Role type, used to distinguish the three-person management roles in the SM scene
  --role.type
    optional    string    body    Role type, Value "AX"indicates the domain level, and "XA" indicates the project level.
  --role_info.app_name
    optional    string    body    Source system. The value can be OC, SC, or OCC.
  --role_info.description
    optional    string    body    Role description.
  --role_info.description_cn
    optional    string    body    Chinese description of role.
  --role_info.display_name
    optional    string    body    Role name.
  --role_info.id
    optional    string    body    Role ID.
  --role_info.native_id
    optional    string    body    Native ID of a role.
  --role_info.policy.Depends.[N].Catalog
    optional    string    body    Third party role catalog.
  --role_info.policy.Depends.[N].Display_name
    optional    string    body    Role name.
  --role_info.policy.Statement.[N].Action.[N]
    optional    array<string>    body    Specify action.
  --role_info.policy.Statement.[N].Effect
    optional    string    body    policy effect.
  --role_info.policy.Statement.[N].Resource
    optional    object    body    Resources specified. The List and Map types are supported.
  --role_info.policy.Version
    optional    string    body    version info.
  --role_info.tag
    optional    string    body    Role type, used to distinguish the three-person management roles in the SM scene
  --role_info.type
    optional    string    body    Role type, Value "AX"indicates the domain level, and "XA" indicates the project level.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateRolePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateRolePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_id": "value",
    "role": {
      "app_name": "value",
      "description": "value",
      "description_cn": "value",
      "display_name": "value",
      "id": "value",
      "native_id": "value",
      "policy": {
        "Depends": [
          {
            "Catalog": "value",
            "Display_name": "value"
          }
        ],
        "Statement": [
          {
            "Action": [
              {}
            ],
            "Effect": "value",
            "Resource": "value"
          }
        ],
        "Version": "value"
      },
      "tag": "value",
      "type": "value"
    },
    "role_info": {
      "app_name": "value",
      "description": "value",
      "description_cn": "value",
      "display_name": "value",
      "id": "value",
      "native_id": "value",
      "policy": {
        "Depends": [
          {
            "Catalog": "value",
            "Display_name": "value"
          }
        ],
        "Statement": [
          {
            "Action": [
              {}
            ],
            "Effect": "value",
            "Resource": "value"
          }
        ],
        "Version": "value"
      },
      "tag": "value",
      "type": "value"
    }
  },
  "path": {
    "role_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateRolePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "role": {
    "app_name": "SC",
    "description": "",
    "description_cn": null,
    "display_name": "policy-test",
    "id": "9aba112969514115895ef535c515811a",
    "native_id": null,
    "policy": {
      "Depends": [],
      "Statement": [
        {
          "Action": [
            "moscapp:system:console",
            "moscapp:organization-vdc:console",
            "moscapp:organization-vdc:list"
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
