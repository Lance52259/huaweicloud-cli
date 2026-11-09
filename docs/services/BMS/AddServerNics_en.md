# AddServerNics

Attaching NICs to a BMS

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers/{{server_id}}/nics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    -
  --nics.[N].subnet_id
    required    string    body    Specifies the subnet ID.
  --nics.[N].ip_address
    optional    string    body    Specifies the IP address.
  --nics.[N].security_groups.[N].id
    optional    string    body    Specifies the id of the security group that the BMS belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BMS AddServerNics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS AddServerNics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nics": [
      {
        "ip_address": "string",
        "security_groups": [
          {
            "id": "string"
          }
        ],
        "subnet_id": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BMS AddServerNics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
