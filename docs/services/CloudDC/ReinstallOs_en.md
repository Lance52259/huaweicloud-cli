# ReinstallOs

This API is used to reinstall an OS using a new OS image. This API an asynchronous. You can query the instance status by calling the **ShowInstanceStatus** API. If the status changes to **pending**, the OS is being reinstalled. If the status changes to **running**, the OS reinstallation is complete.
Prerequisites: The instance is in the running state.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/instances/reinstall`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --password
    required    string    body    Default login password for the instance administrator. For Linux, the administrator is **root**. For Windows, the administrator is **Administrator**.
  --image_id
    optional    string    body    A universally unique identifier (UUID) is a 128-bit number. It is typically represented as 32 hexadecimal characters and divided into five groups that are separated by hyphens. The format is as follows:
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    Specifically,
    
    Each x is a hexadecimal digit (0-9 or a-f).
    The lengths of the five groups are 8 bits, 4 bits, 4 bits, 4 bits, and 12 bits, respectively.
    To match UUIDs in this format, you can use the following regular expression:
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
  --instance_id_set.[N]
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

Run `hcloud CloudDC ReinstallOs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ReinstallOs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image_id": "01939592-e8fe-7d9b-9332-4589486377a4",
    "instance_id_set": [
      {}
    ],
    "password": "Qwe@123asda"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudDC ReinstallOs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instances.[N].id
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

### Successful response example (HTTP 202)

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
