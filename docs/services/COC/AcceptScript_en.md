# AcceptScript

Function: Approve the script.
Constraint: The script can be approved only when the approver is specified and the script is in the To-Be-Approved state.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/job/scripts/{{script_uuid}}/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID.
  --x-user-profile
    optional    string    header    Specifies the IAM 5.0 user information.
  --script_uuid
    required    string    path    Script Uuid
  --status
    required    string    body    Status
    APPROTED: The application is approved.
    REJECTED: The application is rejected.
  --comments
    optional    string    body    Review comments
```

## Examples

1. Run `hcloud COC AcceptScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC AcceptScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "comments": "value",
    "status": "value"
  },
  "path": {
    "script_uuid": "value"
  }
}
```

```bash
hcloud COC AcceptScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    boolean    Indicates the audit result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
