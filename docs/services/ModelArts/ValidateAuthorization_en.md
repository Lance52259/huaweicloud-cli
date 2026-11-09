# ValidateAuthorization

This API is used to check whether a user has the permission to access and use resources in the current workspace. This API is used when you try to access or operate resources in the workspace, and the system needs to check whether you have the required permission. Before using this API, ensure that you have logged in and the workspace exists. If the authentication is successful, the user can access and use resources in the workspace. If the authentication fails, the API returns an error message, for example, insufficient permissions or the workspace does not exist.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/auth`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**: Workspace ID. For details about how to obtain the value, see [[Obtaining Workspaces](ListWorkspace.xml)](tag:hc,hk). If no workspace is created, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
  --requests.[N].action
    required    string    body    **Definition**: Fine-grained action.
    **Range**: N/A
  --requests.[N].action_id
    required    string    body    **Definition**: Random UUID, which is used for locating.
    **Range**: N/A
  --requests.[N].resource
    optional    string    body    **Definition**: Resource ID.
    **Range**: N/A
  --requests.[N].service_attributes.{*}
    optional    string    body    **Definition**: Operation object.
    **Range**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ValidateAuthorization --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ValidateAuthorization --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "requests": [
      {
        "action": "string",
        "action_id": "string",
        "resource": "string",
        "service_attributes": {
          "{*}": "value"
        }
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ValidateAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].action
    string    **Definition**: Fine-grained permission.
    **Range**: N/A
  results.[N].verdict
    string    **Definition**: Authentication result.
    **Range**
    - **allow**: Authenticated.
    - **deny**: Authentication failed.
  results.[N].action_id
    string    **Definition**: Random UUID, which is used to locate faults.
    **Range**: N/A
  results.[N].resource
    string    **Definition**: Request resource.
    **Range**: N/A
  results.[N].cause.[N].policy_name
    string    **Definition**: Policy name.
    **Range**: N/A
  results.[N].cause.[N].condition.[N].key
    string    **Definition**: Operation attribute.
    **Range**: N/A
  results.[N].cause.[N].condition.[N].operator
    string    **Definition**: Operator.
    **Range**: N/A
  results.[N].cause.[N].condition.[N].value.[N]
    array<string>    **Definition**: Operator value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "action": "modelarts:trainJob:get",
      "action_id": "cf6ad5b9_bd73_4354_b663_364348597e29",
      "verdict": "allow"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
