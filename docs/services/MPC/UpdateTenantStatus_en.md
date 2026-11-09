# UpdateTenantStatus

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `PUT /v1/services/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --effect
    optional    integer    body    -
  --resources.[N].resourceInfos.[N].resourceId
    optional    string    body    -
  --resources.[N].resourceInfos.[N].resourceType
    optional    string    body    -
  --resources.[N].tenantId
    optional    string    body    -
  --scene
    optional    string    body    -
  --status
    optional    integer    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC UpdateTenantStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC UpdateTenantStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "effect": 0,
    "resources": [
      {
        "resourceInfos": [
          {
            "resourceId": "string",
            "resourceType": "string"
          }
        ],
        "tenantId": "string"
      }
    ],
    "scene": "string",
    "status": 0
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC UpdateTenantStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobId
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobId": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
