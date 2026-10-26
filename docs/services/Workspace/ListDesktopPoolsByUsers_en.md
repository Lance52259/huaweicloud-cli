# ListDesktopPoolsByUsers

Lists desktop pools associated with a user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools/statistics/by-users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopPoolsByUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopPoolsByUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopPoolsByUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
