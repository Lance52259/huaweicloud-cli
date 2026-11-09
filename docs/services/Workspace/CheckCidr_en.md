# CheckCidr

Checks whether tenant network segments conflict with each other and returns the list of conflicting network segments.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/check-cidr`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    body    AZ used for subscribing to the service.
  --tenant_cidrs.[N]
    optional    array<string>    body    Tenant network segment.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CheckCidr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CheckCidr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "string",
    "tenant_cidrs": [
      {}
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
hcloud Workspace CheckCidr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  manage_cidrs.[N]
    array<string>    Planned conflicting network segment.
  conflict_cidrs.[N]
    array<string>    Overlapped part between tenant network segments and conflicting network segments.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "conflict_cidrs": [
    "215.128.0.0/11"
  ],
  "manage_cidrs": [
    "215.0.0.0/11"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
