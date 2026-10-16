# BatchDeleteServerGroupMember

Remove the Elastic Cloud Server (ECS) from the cloud server group. After removal, the ECS will no longer follow the anti-affinity policy with other members in the cloud server group.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/os-server-groups/{{server_group_id}}/remove_members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    -
  --server_ids.[N]
    required    array<string>    body    -
```

## Examples

1. Run `hcloud ECS BatchDeleteServerGroupMember --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS BatchDeleteServerGroupMember --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_group_id": "value"
  }
}
```

```bash
hcloud ECS BatchDeleteServerGroupMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    -
  servers.[N].status
    string    -
  servers.[N].server_id
    string    -
  servers.[N].fail_reason
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "fail_reason": "string",
      "server_id": "string",
      "status": "string"
    }
  ],
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
