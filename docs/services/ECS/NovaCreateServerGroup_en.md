# NovaCreateServerGroup

This API is used to create an ECS group.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/os-server-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_group.name
    required    string    body    Specifies the ECS group name. The value contains 1 to 255 characters.
  --server_group.policies.[N]
    required    array<string>    body    Specifies the policies associated with the ECS group. Options:
    
    anti-affinity: ECSs in this group must be deployed on different hosts.
    affinity: ECSs in this group must be deployed on the same host.
    soft-anti-affinity: ECSs in this group are deployed on different hosts if possible. If the ECSs cannot be deployed on different hosts, deploy them based on the actual condition for successful ECS creation.
    soft-affinity: ECSs in this group are deployed on the same host if possible. If the ECSs cannot be deployed on the same host, deploy them based on the actual condition for successful ECS creation.
    NOTE:
    Only the anti-affinity policy is supported. The other three policies are retained to be compatible with native APIs. However, you are not advised to use the other three policies.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaCreateServerGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaCreateServerGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "server_group": {
      "name": "value",
      "policies": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaCreateServerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  server_group.id
    string    Specifies the ECS group UUID.
  server_group.name
    string    Specifies the ECS group name.
  server_group.members.[N]
    array<string>    Specifies the ECSs in an ECS group.
  server_group.metadata.{*}
    string    Specifies the ECS group metadata.
  server_group.policies.[N]
    array<string>    Specifies the policies associated with the ECS group. Options:
    anti-affinity: ECSs in this group must be deployed on different hosts.
    affinity: ECSs in this group must be deployed on the same host.
    soft-anti-affinity: ECSs in this group are deployed on different hosts if possible. If the ECSs cannot be deployed on different hosts, deploy them based on the actual condition for successful ECS creation.
    soft-affinity: ECSs in this group are deployed on the same host if possible. If the ECSs cannot be deployed on the same host, deploy them based on the actual condition for successful ECS creation.
    NOTE:
    Only anti-affinity policies are supported. You are not advised to use other policies. If other policies are used, creating the ECS group will fail.
  server_group.project_id
    string    Specifies the tenant ID in UUID format for the ECS group.
    
    This parameter is supported in microversion 2.13 and later.
  server_group.user_id
    string    Specifies the user ID in UUID format for the ECS group. This parameter is supported in microversion 2.13 and later.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server_group": {
    "id": "5bbcc3c4-1da2-4437-a48a-66f15b1b13f9",
    "members": [],
    "metadata": {},
    "name": "test",
    "policies": [
      "anti-affinity"
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
