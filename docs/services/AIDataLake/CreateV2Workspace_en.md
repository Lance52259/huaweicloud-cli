# CreateV2Workspace

Create Workspace. Users can create through this API Workspace, supporting name, description, MetaStoreID, enterprise project ID, and tags, returning workspace details. This API is synchronous, with no companion API. Create Workspace API has name uniqueness validation, does not support creating workspaces with duplicate names, and a single account can have at most 5 workspaces.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --metastore_id
    required    string    body    **Parameter Description**: LakeFormation service instance ID.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
  --name
    required    string    body    **Parameter Description**: Workspace name.
    **Value Range**: Length is 4-32 characters, combination of English letters, numbers, underscores and hyphens.
  --cross_tenant_access
    optional    boolean    body    **Parameter Description**: Whether cross-tenant access is allowed.
    **Value Range**: 
      - true: Cross-tenant access allowed.
      - false: Cross-tenant access not allowed.
  --description
    optional    string    body    **Parameter Description**: User-entered description.
    **Value Range**: Length is 0-255 characters, combination of Chinese characters, English letters, numbers and special characters.
  --enterprise_project_id
    optional    string    body    **Parameter Description**: Enterprise project ID.
    **Value Range**: Length is 0-128 characters, combination of English letters, numbers, underscores and hyphens.
  --tags.[N].key
    optional    string    body    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  --tags.[N].value
    optional    string    body    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  --target_domain_id
    optional    string    body    **Parameter Description**: Target tenant domain ID。
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
  --target_project_id
    optional    string    body    **Parameter Description**: Target tenant project ID。
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2Workspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2Workspace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cross_tenant_access": true,
    "description": "value",
    "enterprise_project_id": "value",
    "metastore_id": "value",
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "target_domain_id": "value",
    "target_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2Workspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
