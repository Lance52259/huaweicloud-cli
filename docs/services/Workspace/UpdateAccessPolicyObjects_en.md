# UpdateAccessPolicyObjects

Updates the object to which a specified access policy is applied.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/access-policy/{{access_policy_id}}/objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_policy_id
    required    string    path    Access policy ID.
  --policy_objects_list.[N].object_id
    optional    string    body    ID of an object in the blacklist.
  --policy_objects_list.[N].object_name
    optional    string    body    Object name This parameter will not be verified later.
  --policy_objects_list.[N].object_type
    optional    string    body    Object type
    * USER: user
    * USERGROUP: user group
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateAccessPolicyObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateAccessPolicyObjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy_objects_list": [
      {
        "object_id": "string",
        "object_name": "string",
        "object_type": "USER"
      }
    ]
  },
  "path": {
    "access_policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateAccessPolicyObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
