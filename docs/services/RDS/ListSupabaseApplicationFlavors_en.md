# ListSupabaseApplicationFlavors

Query available flavors, including the saleable status and supported versions of each AZ.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/ai-application/supabase/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    -
  --az_code
    optional    string    query    -
  --is_free
    optional    boolean    query    -
  --mode
    optional    string    query    -
  --spec_code
    optional    string    query    -
  --version
    optional    string    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSupabaseApplicationFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSupabaseApplicationFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "az_code": "value",
    "is_free": true,
    "mode": "value",
    "spec_code": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListSupabaseApplicationFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors
    array    -
  flavors.availability_zones
    array    -
  flavors.availability_zones.code
    string    -
  flavors.availability_zones.status
    string    -
  flavors.group_type
    string    -
  flavors.id
    string    -
  flavors.mode
    string    -
  flavors.ram
    integer    -
  flavors.spec_code
    string    -
  flavors.vcpus
    integer    -
  flavors.version
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "availability_zones": [
        {
          "code": "string",
          "status": "string"
        }
      ],
      "group_type": "string",
      "id": "string",
      "mode": "string",
      "ram": 0,
      "spec_code": "string",
      "vcpus": 0,
      "version": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
