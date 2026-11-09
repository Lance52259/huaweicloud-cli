# CreateBindPublic

This API is used to enable public network access.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/public/open`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose public network access you want to enable.
  --eip.band_width.size
    required    integer    body    Bandwidth range. Unit: Mbit/s
  --is_auto_pay
    optional    integer    body    -
  --white_list
    optional    string    body    Specifies the public network access control trustlist.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS CreateBindPublic/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateBindPublic/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "eip": {
      "band_width": {
        "size": 5
      }
    },
    "is_auto_pay": 0,
    "white_list": "string"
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
hcloud CSS CreateBindPublic/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    Operations. The fixed value is **bindZone**, indicating that the binding is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "bindZone"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
