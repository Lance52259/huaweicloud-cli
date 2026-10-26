# ListRolesAndPolicies

Query roles amd policies.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://accessip:port/rest/vdc/v3.0/OS-ROLE/roles/third-party/roles"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|150 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/OS-ROLE/roles/third-party/roles`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    optional    string    query    Tenant ID. This parameter is mandatory when a user on ManageOne Operation Portal for Tenants is called, and is optional when a user on ManageOne Operation Portal for Admins is called.
  --fine_grained
    optional    boolean    query    Whether fine-grained actions for cloud services are supported.
  --is_system
    optional    string    query    xxx.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 100.
  --location
    optional    string    query    Query scope. The value can be local, all, or the account ID used for cloud federation. If multiple account IDs are used, separate them with commas.
  --scope
    optional    string    query    Scope. The value can be domain or project.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --vdc_level
    optional    integer    query    Vdc level. The value is the VDC level to which the operator belongs. The value ranges from 1 to 5.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListRolesAndPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListRolesAndPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "fine_grained": true,
    "is_system": "value",
    "limit": 1,
    "location": "value",
    "scope": "value",
    "start": 1,
    "vdc_level": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListRolesAndPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "custom_roles": [
    {
      "app_name": "SC",
      "catalog": "CUSTOMED",
      "cloud_platform": "private_cloud",
      "description": "ecs write",
      "description_cn": null,
      "display_name": "TEST3",
      "display_type": "custom_role",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "domain_name": "domain_name",
      "flag": null,
      "id": "5538c0337fa14c5d90ac3120b9636739",
      "name": "custom_9d15876f884842c282aba14e53f7959e_2",
      "policy": {
        "Depends": [],
        "Statement": [
          {
            "Action": [
              "ecs:cloudServers:detachVolume",
              "ecs:cloudServers:attach",
              "ecs:cloudServers:delete",
              "ecs:cloudServers:reboot",
              "ecs:cloudServers:start",
              "ecs:cloudServers:stop",
              "ecs:cloudServers:rollbackSnapshot",
              "ecs:cloudServers:createSnapshot",
              "ecs:cloudServerNics:delete",
              "ecs:cloudServers:addNics",
              "ecs:cloudServers:metadataManage",
              "ecs:serverGroups:manage",
              "ecs:cloudServers:clone",
              "ecs:cloudServers:vnc",
              "ecs:cloudServers:reinstallos",
              "ecs:cloudServers:put",
              "ecs:cloudServers:create",
              "ecs:cloudServers:changeOS",
              "ecs:cloudServers:resetPassword",
              "ecs:cloudServers:resize"
            ],
            "Effect": "Allow",
            "Resource": null
          }
        ],
        "Version": "1.1"
      },
      "tag": "all",
      "type": "XA"
    }
  ],
  "system_roles": [
    {
      "app_name": "SC",
      "catalog": "BASE",
      "cloud_platform": "private_cloud",
      "description": "Tenant Guest (Exclude IAM)",
      "description_cn": "Tenant Guest (Exclude IAM)",
      "display_name": "Tenant Guest",
      "display_type": "system_role",
      "domain_id": null,
      "domain_name": null,
      "flag": null,
      "id": "fa163e258f6fdf4a0ac2d5b47ce168dd",
      "name": "readonly",
      "policy": {
        "Depends": [],
        "Statement": [
          {
            "Action": [
              "::Get",
              "::List"
            ],
            "Effect": "Allow",
            "Resource": null
          },
          {
            "Action": [
              "identity:*"
            ],
            "Effect": "Deny",
            "Resource": null
          }
        ],
        "Version": "1.0"
      },
      "tag": "all",
      "type": "AA"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
