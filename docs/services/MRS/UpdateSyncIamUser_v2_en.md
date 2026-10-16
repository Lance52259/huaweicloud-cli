# UpdateSyncIamUser

This API is used to synchronize IAM users and user groups to Manager. If a user is specified, the IAM user group the user belongs is also synchronized.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/iam-sync-user`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --group_names.[N]
    optional    array<string>    body    IAM user group to be synchronized
  --is_all_sync
    optional    boolean    body    Whether to perform full synchronization. **true** indicates full synchronization, and **false** indicates synchronization of specified users and user groups. The default value is **false**.
  --user_names.[N]
    optional    array<string>    body    IAM user to be synchronized
```

## Examples

1. Run `hcloud MRS UpdateSyncIamUser/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateSyncIamUser/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_names": [
      {}
    ],
    "is_all_sync": true,
    "user_names": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS UpdateSyncIamUser/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "state": "synchronizing"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
