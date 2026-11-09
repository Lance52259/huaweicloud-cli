# BatchUpdateTargetOfPolicyGroup

Batch adds or deletes objects to which a policy group is applied.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/policy-groups/{{policy_group_id}}/targets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_group_id
    required    string    path    Policy group ID.
  --add.[N].target_domain
    optional    string    body    Domain that the object belongs to.
  --add.[N].target_id
    optional    string    body    Object ID.
  --add.[N].target_name
    optional    string    body    Object name, which contains a maximum of 64 characters.
  --add.[N].target_type
    optional    string    body    Object type.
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
  --delete.[N].target_domain
    optional    string    body    Domain that the object belongs to.
  --delete.[N].target_id
    optional    string    body    Object ID.
  --delete.[N].target_name
    optional    string    body    Object name, which contains a maximum of 64 characters.
  --delete.[N].target_type
    optional    string    body    Object type.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchUpdateTargetOfPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchUpdateTargetOfPolicyGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "add": [
      {
        "target_domain": "string",
        "target_id": "string",
        "target_name": "string",
        "target_type": "INSTANCE"
      }
    ],
    "delete": [
      {
        "target_domain": "string",
        "target_id": "string",
        "target_name": "string",
        "target_type": "INSTANCE"
      }
    ]
  },
  "path": {
    "policy_group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchUpdateTargetOfPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
