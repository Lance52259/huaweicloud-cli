# ListAvailableZones

This API is used to query AZs where CBH is available.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/available-zone`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CBH ListAvailableZones/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  availability_zone.[N].region_id
    string    AZ ID.
  availability_zone.[N].id
    string    AZ ID.
  availability_zone.[N].display_name
    string    Displayed AZ name.
  availability_zone.[N].status
    string    AZ status.
    - Running
  availability_zone.[N].type
    string    AZ type.
    - Core: core AZ
    - Dedicated: dedicated AZ, which is open only to internal users.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zone": [
    {
      "display_name": "AZ 1",
      "id": "cn-north-4a",
      "region_id": "cn-north-4",
      "status": "Running",
      "type": "Core"
    },
    {
      "display_name": "AZ 2",
      "id": "cn-north-4b",
      "region_id": "cn-north-4",
      "status": "Running",
      "type": "Core"
    },
    {
      "display_name": "AZ 3",
      "id": "cn-north-4c",
      "region_id": "cn-north-4",
      "status": "Running",
      "type": "Core"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
