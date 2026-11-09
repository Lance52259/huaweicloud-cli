# CreateServiceAgency

This API is used to create an agency based on the role and scope in the body and assign the policy to the agency.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/agency`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --organizations.[N].account_id
    optional    string    body    Role ID.
  --organizations.[N].organization_id
    optional    string    body    Role ID.
  --role_descriptions.[N].description
    optional    string    body    Description.
  --role_descriptions.[N].display_name
    optional    string    body    Role name.
  --role_descriptions.[N].id
    optional    string    body    Role ID.
  --role_descriptions.[N].role_description
    optional    string    body    Role description.
  --role_descriptions.[N].scope
    optional    string    body    Role scope.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateServiceAgency/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateServiceAgency/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "organizations": [
      {
        "account_id": "78ce06b9b2484e9a8c40d38ca081c222",
        "organization_id": "78ce06b9b2484e9a8c40d38ca081c222"
      }
    ],
    "role_descriptions": [
      {
        "description": "Obtain tenant resource information from RMS.",
        "display_name": "RMS ReadOnlyAccess",
        "id": "78ce06b9b2484e9a8c40d38ca081c222",
        "role_description": "Read-only permissions for RMS.",
        "scope": "DOMAIN"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateServiceAgency/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 403)

```json
{
  "error_code": "csb.00180005",
  "error_msg": "Do not have the permission to create agency details. Ask the administrator to add the iam:agencies:createAgency permission."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "csb.00180001",
  "error_msg": "The system is busy. Please try again later."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
