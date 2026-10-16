# ListGroupUser

Querying Users Associated with a User Group.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/rest/vdc/v3.2/groups/{group_id}/users?start=0&limit=10"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|240 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.2/groups/{{group_id}}/users`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    User group ID.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 100. The default value is 100.
  --name
    optional    string    query    Name used for fuzzy search.
  --other_domain
    optional    boolean    query    Whether to query the user list of other tenants. The values are true and false. The default value is false, indicating that users in the same tenant as the user group are queried. If the value is true, users in other tenants are queried.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default).
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListGroupUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListGroupUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "other_domain": true,
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListGroupUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "users": [
    {
      "access_mode": null,
      "auth_type": "0",
      "create_at": 1690635296000,
      "description": "after",
      "display_name": "display_name",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "domain_name": "domain_name",
      "enabled": true,
      "group_count": null,
      "id": "236b038f4d8445dc8bad18ec744606db",
      "ldap_id": null,
      "login_at": 0,
      "name": "name",
      "preseted": false,
      "tag": "all",
      "user_type": null,
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a",
      "vdc_name": "vdc_name"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
