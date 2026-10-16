# ListPolicyTemplate

This interface is used to query the brief information list of a policy template, including the policy information and application object information. When creating a policy group, you can adjust the configuration based on the existing policy template to quickly create a policy group.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/policy-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried. Range: 1 to 100.
  --offset
    optional    integer    query    Query offset
  --policy_group_name
    optional    string    query    Filters results based on the policy template name.
```

## Examples

```bash
hcloud WorkspaceApp ListPolicyTemplate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N].id
    string    Unique policy group ID.
  items.[N].name
    string    Policy group name.
  items.[N].priority
    integer    Priority.
  items.[N].description
    string    Server group description.
  items.[N].create_time
    string    Time when a policy group was created.
  items.[N].update_time
    string    Time when a policy group was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "create_time": "2023-05-29T07:39:50.509Z",
      "description": "test0001",
      "id": "572947120093396992",
      "name": "test0001",
      "priority": 0,
      "update_time": "2023-05-29T07:39:50.509Z"
    },
    {
      "create_time": "2023-05-29T07:30:03.324Z",
      "description": "",
      "id": "572944657261002752",
      "name": "tsfasdfas",
      "priority": 0,
      "update_time": "2023-05-29T07:30:03.324Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
