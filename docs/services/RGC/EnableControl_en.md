# EnableControl

This API is used to enable a governance policy for an OU in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/governance/controls/enable`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --identifier
    required    string    body    Governance policy ID.
  --target_identifier
    required    string    body    ID of an OU.
  --parameters.[N].key
    optional    string    body    Name of a policy parameter.
  --parameters.[N].value
    optional    object    body    Value of a policy parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RGC EnableControl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC EnableControl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "identifier": "string",
    "parameters": [
      {
        "key": "string",
        "value": {}
      }
    ],
    "target_identifier": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RGC EnableControl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  control_operate_request_id
    string    Operation ID of a governance policy.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "control_operate_request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
