# ListAccessPolicyObjects

Queries the object to which a specified access policy is applied.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/access-policy/{{access_policy_id}}/objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_policy_id
    required    string    path    Access policy ID.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 2000 and defaults to 10.
  --offset
    optional    integer    query    Offset. The value ranges from 0 to 1999 and defaults to 0.
```

## Examples

```bash
hcloud Workspace ListAccessPolicyObjects --cli-profile=profileName --project_id=value --access_policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_objects_list.[N].object_id
    string    ID of an object in the blacklist.
  policy_objects_list.[N].object_name
    string    Object name
  policy_objects_list.[N].object_type
    string    Object type
    * USER: user
    * USERGROUP: user group
  policy_objects_list.[N].object_domain
    string    Domain name.
  total
    integer    Number of objects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_objects_list": [
    {
      "object_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "object_name": "test1",
      "object_type": "USER"
    },
    {
      "object_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "object_name": "test2",
      "object_type": "USER"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
