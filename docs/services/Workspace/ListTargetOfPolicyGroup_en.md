# ListTargetOfPolicyGroup

Queries objects to which a policy group is applied.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/policy-groups/{{policy_group_id}}/targets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_group_id
    required    string    path    Policy group ID.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 1000.
  --offset
    optional    string    query    Offset.
  --target_name
    optional    string    query    Object name. Fuzzy search is supported.
  --target_type
    optional    string    query    Object type. Options:
    - **INSTANCE**: desktops
    - **USER**: users
    - **OU**: organization units
    - **CLIENTIP**: terminal IP addresses
```

## Examples

1. Run `hcloud Workspace ListTargetOfPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListTargetOfPolicyGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "policy_group_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": "value",
    "target_name": "value",
    "target_type": "value"
  }
}
```

```bash
hcloud Workspace ListTargetOfPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  targets.[N].target_id
    string    Object ID.
  targets.[N].target_name
    string    Object name, which contains a maximum of 64 characters.
  targets.[N].target_type
    string    Object type.
    - **INSTANCE**: desktops
    - **target_id**: desktop SIDs
    - **target_name**: desktop names
    - **USER**: users
    - **target_id**: user IDs
    - **target_name**: usernames
    - **USERGROUP**: user groups
    - **target_id**: user group IDs
    - **target_name**: user group names
    - **CLIENTIP**: terminal IP addresses
    - **target_id**: terminal IP addresses
    - **target_name**: terminal IP addresses
    - **OU**: organizational units
    - **target_id**: OU IDs
    - **target_name**: OU names
    - **DESKTOPSPOOL**: desktop pools
    - **target_id**: desktop pool IDs
    - **target_name**: desktop pool names
    - **ALL**: all desktops
    - **target_id**: default-apply-all-targets
    - **target_name**: All-Targets
    - **DESKTOP_TAG**: desktop tag
    - **target_id**: tag key|tag value
    - **target_name**: tag key|tag value
  targets.[N].target_domain
    string    Domain that the object belongs to.
  total_count
    integer    Number of users in the list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "targets": [
    {
      "target_id": "S-1-5-21-1065092785-1316984780-3147557180-9999",
      "target_name": "All-Targets-123",
      "target_type": "USER"
    },
    {
      "target_id": "192.168.1.1",
      "target_name": "192.168.1.1",
      "target_type": "CLIENTIP"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
