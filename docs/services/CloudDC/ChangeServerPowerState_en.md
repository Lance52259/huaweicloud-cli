# ChangeServerPowerState

This API is used to modify the power status of a co-located server. This API is asynchronous. The power status modification result can be obtained from the co-located server information.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/physicalservers/power-state`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Power supply operations.
  --server_id_set.[N]
    optional    array<string>    body    A universally unique identifier (UUID) is a 128-bit number. It is typically represented as 32 hexadecimal characters and divided into five groups that are separated by hyphens. The format is as follows:
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    Specifically,
    
    Each x is a hexadecimal digit (0-9 or a-f).
    The lengths of the five groups are 8 bits, 4 bits, 4 bits, 4 bits, and 12 bits, respectively.
    To match UUIDs in this format, you can use the following regular expression:
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudDC ChangeServerPowerState --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ChangeServerPowerState --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "power on",
    "server_id_set": [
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
hcloud CloudDC ChangeServerPowerState --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  physical_servers.[N].id
    string    A universally unique identifier (UUID) is a 128-bit number. It is typically represented as 32 hexadecimal characters and divided into five groups that are separated by hyphens. The format is as follows:
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    Specifically,
    
    Each x is a hexadecimal digit (0-9 or a-f).
    The lengths of the five groups are 8 bits, 4 bits, 4 bits, 4 bits, and 12 bits, respectively.
    To match UUIDs in this format, you can use the following regular expression:
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
