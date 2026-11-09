# AuthorizeAccessKeys

This API is used to grant the access permission of an application AK to a cryptographic service cluster.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/authorize-access-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cryptographic cluster to be bound to an application.
  --access_key_ids.[N]
    required    array<string>    body    ID list of application AKs to be authorized. If all AK permissions need to be granted to the application, input only element **all**, for example, ** {"access_key_ids": ["all"]}**.
  --app_id
    required    string    body    ID of the application to be bound.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS AuthorizeAccessKeys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS AuthorizeAccessKeys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_key_ids": [
      {}
    ],
    "app_id": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS AuthorizeAccessKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_keys.[N]
    array<string>    AK ID list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_keys": [
    "a6bbf0be-79f3-4f66-858a-0fdcb96dfbb3"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
