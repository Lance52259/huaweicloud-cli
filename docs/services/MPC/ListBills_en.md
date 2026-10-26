# ListBills

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1.0/bills/statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --end_time
    required    string    query    -
  --resource_type
    required    string    query    -
  --start_time
    required    string    query    -
  --limit
    optional    string    query    -
  --start
    optional    string    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListBills --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListBills --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "end_time": "value",
    "limit": "value",
    "resource_type": "value",
    "start": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListBills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bills.[N].project_id
    string    -
  bills.[N].resource_id
    string    -
  bills.[N].resource_spec_code
    string    -
  bills.[N].resource_type
    string    -
  bills.[N].accumulate_factor_name
    string    -
  bills.[N].accumulate_factor_value
    string    -
  is_truncated
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bills": [
    {
      "accumulate_factor_name": "string",
      "accumulate_factor_value": "string",
      "project_id": "string",
      "resource_id": "string",
      "resource_spec_code": "string",
      "resource_type": "string"
    }
  ],
  "is_truncated": 0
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
