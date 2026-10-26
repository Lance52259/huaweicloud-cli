# ShowAvailableResource

Query available resource

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/baremetalservers/available_resource`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    array<string>    query    -
  --check_limit
    optional    array<string>    query    -
  --dec_project_id
    optional    array<string>    query    -
  --expectation
    optional    array<string>    query    -
  --flavor_id
    optional    array<string>    query    -
  --resource_type
    optional    array<string>    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BMS ShowAvailableResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS ShowAvailableResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": [
      "value1"
    ],
    "check_limit": [
      "value1"
    ],
    "dec_project_id": [
      "value1"
    ],
    "expectation": [
      "value1"
    ],
    "flavor_id": [
      "value1"
    ],
    "resource_type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BMS ShowAvailableResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  available_resource.[N].availability_zone
    string    -
  available_resource.[N].flavors.[N].flavor_id
    string    -
  available_resource.[N].flavors.[N].count
    integer    -
  available_resource.[N].flavors.[N].status
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
