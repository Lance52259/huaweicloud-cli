# AddPolicyGroup

This API is used to copy a policy group. You can copy an existing premium or container edition policy group to create a new one.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/policy/group`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --group_id
    required    string    body    **Definition**
    ID of the policy group to be copied. Only premium and container edition policy groups can be copied.
    **Constraints**
    You need to use the ListPolicyGroup API to query premium and container edition policy groups. In the response body of the ListPolicyGroup API, the **group_id** whose **support_version** is **hss.version.container.enterprise** or **hss.version.premium** is the ID of the policy group that can be copied.
    **Range**
    36 to 64 characters
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Policy group name.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 32 characters. The value can contain only letters, numbers, commas (,), periods (.), spaces, underscores (_), and hyphens (-), and cannot start with **default_policy_group**.
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description of a policy group
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters. The value can contain only letters, numbers, commas (,), periods (.), spaces, underscores (_), and hyphens (-).
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS AddPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddPolicyGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "group_id": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AddPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
