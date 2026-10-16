# ShowUserAccessStages

Queries duration data of each phase of Workspace or Application Streaming.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/metrics/access-stages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --transaction_id
    required    string    query    Transaction ID.
```

## Examples

```bash
hcloud Workspace ShowUserAccessStages --cli-profile=profileName --project_id=value --transaction_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  username
    string    Username.
  biz_type
    string    Access phase. | The options are **APP** (application), **SHARE_APP** (application), **DESKTOP** (desktop), and **VDI** (desktop).
  stages.[N].stage
    string    Access phase. | The options are **LOGIN** (login), **PRECONNECT** (pre-connection), **CONNECT** (connection), **MAIN_AUTH** (primary authentication), **MFA_AUTH** (auxiliary authentication), and **CLICK_ICON** (clicking an application or desktop).
  stages.[N].duration
    integer    Time consumed, in millisecond.
  stages.[N].is_success
    boolean    Whether the access phase is successful.
  stages.[N].start_time
    integer    Start timestamp.
  stages.[N].end_time
    integer    End timestamp.
  stages.[N].error_code
    string    Error code.
  stages.[N].error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "biz_type": "APP",
  "stages": [
    {
      "duration": 500,
      "end_time": 1724328355052,
      "error_code": "WKS.00000000",
      "error_msg": "OK",
      "is_success": true,
      "stage": "LOGIN",
      "start_time": 1724328355052
    }
  ],
  "username": "user001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
