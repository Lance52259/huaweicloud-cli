# ListAdOuUsers

Queries users in an OU.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/ou-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ou_dn
    required    string    query    Domain name address of the OU.
  --has_existed
    optional    boolean    query    Whether the user exists.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. If this parameter is not specified, all desktops that meet the search criteria are returned.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --user_name
    optional    string    query    Username. Fuzzy search is supported.
```

## Examples

1. Run `hcloud Workspace ListAdOuUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListAdOuUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "has_existed": true,
    "limit": 1,
    "offset": 1,
    "ou_dn": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Workspace ListAdOuUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user_infos.[N].user_name
    string    Name.
  user_infos.[N].expired_time
    string    Expiration time. The value **–1** means never expiring.
  user_infos.[N].has_existed
    boolean    Whether the user exists in the user list.
  total_count
    integer    Number of users.
  enable_create_count
    integer    Number of users that can be created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "user_infos": [
    {
      "expired_time": "2022-12-17 00:00:00",
      "has_existed": false,
      "user_name": "wksmanager"
    },
    {
      "expired_time": "-1",
      "has_existed": false,
      "user_name": "wksmanager"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
