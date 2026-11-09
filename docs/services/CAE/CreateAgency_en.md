# CreateAgency

This API is used to create an agency.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/agencies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: Agency.
  --metadata.name
    required    string    body    Agency name. Fixed value: cae_trust.
  --metadata.missing_roles.[N]
    optional    array<string>    body    List of missing agency permissions.
  --metadata.roles.[N]
    optional    array<string>    body    List of existing agency permissions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateAgency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "Agency",
    "metadata": {
      "missing_roles": [
        {}
      ],
      "name": "cae_trust",
      "roles": [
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
hcloud CAE CreateAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
