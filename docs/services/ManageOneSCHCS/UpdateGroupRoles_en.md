# UpdateGroupRoles

Updating Permissions of a User Group.

call the sample for curl:

```

curl -v -H "Content-Type:application/json" -X PUT -d "{json}"
"https://ip:port/rest/vdc/v3.2/groups/2ab7110a69b24b91861264b62ab36e23/roles"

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
- Request: `PUT /rest/vdc/v3.2/groups/{{group_id}}/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    User group ID.
  --group.action
    required    string    body    add or delete.
  --group.roles.[N].id
    required    string    body    Indicates the permission ID.
  --group.roles.[N].inherit
    required    boolean    body    Indicates whether the permission is inherited, ECS policies do not support authorization inheritance.
  --group.account_id
    optional    string    body    Account for enabling cloud federation with Huawei Cloud Stack. To assign a role to the account, you must specify the account ID.
  --group.roles.[N].targets.[N].id
    optional    string    body    Indicates the resource space ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateGroupRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateGroupRoles --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group": {
      "account_id": "value",
      "action": "value",
      "roles": [
        {
          "id": "value",
          "inherit": true,
          "targets": [
            {
              "id": "value"
            }
          ]
        }
      ]
    }
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateGroupRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
