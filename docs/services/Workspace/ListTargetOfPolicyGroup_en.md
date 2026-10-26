# ListTargetOfPolicyGroup

Queries objects to which a policy group is applied.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/policy-groups/{{policy_group_id}}/targets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListTargetOfPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListTargetOfPolicyGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListTargetOfPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
