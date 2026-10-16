# DeleteInstances

This API is used to batch delete instances from a specified managed server. This API is asynchronous. You can call the **ShowInstanceStatus** API to query the instance status. If the status of an instance changes from **shutting-down** to **terminated**, the instance has been deleted.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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

1. Run `hcloud CloudDC DeleteInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC DeleteInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_id_set": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CloudDC DeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
