# BatchAddServerGroupMember

Add the cloud server to the cloud server group. After successful addition, the cloud server will be created on a different host from other members in the group as much as possible.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/cloudservers/os-server-groups/{{server_group_id}}/add_members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    -
  --server_ids.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS BatchAddServerGroupMember --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS BatchAddServerGroupMember --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS BatchAddServerGroupMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
