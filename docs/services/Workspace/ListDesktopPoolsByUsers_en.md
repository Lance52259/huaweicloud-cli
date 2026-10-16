# ListDesktopPoolsByUsers

Lists desktop pools associated with a user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools/statistics/by-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. The value ranges from 0 to 10. The default value is **10**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --user_ids
    optional    array<string>    query    List of user IDs to be queried.
```

## Examples

1. Run `hcloud Workspace ListDesktopPoolsByUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopPoolsByUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "user_ids": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktopPoolsByUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].user_id
    string    User ID.
  users.[N].desktop_pool_count
    integer    Number of desktop pools.
  users.[N].desktop_pools.[N].desktop_pool_id
    string    Desktop pool ID.
  users.[N].desktop_pools.[N].desktop_pool_name
    string    Desktop pool name.
  users.[N].desktop_pools.[N].is_attached
    boolean    Whether a desktop is assigned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "desktop_pools": [
        {
          "desktop_pool_id": "1ad74b36-0de7-45fe-aed3-6cb047d69e99",
          "desktop_pool_name": "yay-test",
          "is_attached": false
        }
      ],
      "user_id": "user_id"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
