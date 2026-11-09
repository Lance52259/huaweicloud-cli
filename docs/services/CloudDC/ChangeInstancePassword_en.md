# ChangeInstancePassword

This API is used to change the passwords of the management account (user **root** or **Administrator**) for logging in to servers. 
Prerequisites: The instance is in the running state.
This API is synchronous. The passwords can be all changed or all fail to be changed.
Constraints:
There is no password complexity check that meets security requirements. No error message is displayed after an insecure password is entered.
The new password takes effect after the server is started or restarted (by calling the **ChangeServerPowerState** API).

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/instances/password`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --new_password
    required    string    body    Default login password for the instance administrator. For Linux, the administrator is **root**. For Windows, the administrator is **Administrator**.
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

Run `hcloud CloudDC ChangeInstancePassword --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ChangeInstancePassword --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_id_set": [
      {}
    ],
    "new_password": "Qwe@123asda"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudDC ChangeInstancePassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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
