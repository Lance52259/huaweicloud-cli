# ListInstanceSessions

This API is used to obtain instance sessions.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sessions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --node_id
    optional    string    query    **Definition**
    Node ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL ListInstanceSessions --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "node_sessions": [
    {
      "node_id": "8436a91546294036b75931e879882200in06",
      "sessions": [
        {
          "addr": "127.0.0.1:8080",
          "age": 8888581,
          "cmd": "get",
          "db": 0,
          "fd": 1311,
          "id": 54487,
          "idle": 8888581,
          "multi": -1,
          "name": "cli",
          "psub": 0,
          "sub": 0
        }
      ],
      "total_count": 1
    },
    {
      "node_id": "8123sa46294daw13def423fw79882200in06",
      "sessions": [
        {
          "addr": "127.0.0.1:8080",
          "age": 3124124,
          "cmd": "get",
          "db": 0,
          "fd": 1312,
          "id": 54488,
          "idle": 4414141,
          "multi": -1,
          "name": "cli",
          "psub": 0,
          "sub": 0
        }
      ],
      "total_count": 1
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
