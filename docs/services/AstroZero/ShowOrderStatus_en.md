# ShowOrderStatus

Querying the Tenant Provisioning Status in the Campaign Period

- Service: AstroZero (AstroZero)
- API Version: v1
- Request: `POST /rest/astro-zero/v1.0/service/queryTenant`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    body    Tenant Id
  --end_time
    required    string    body    Activity end time
  --start_time
    required    string    body    Activity start time
```

## Examples

```bash
hcloud AstroZero ShowOrderStatus --cli-profile=profileName --domain_id=value --end_time=value --start_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resCode
    string    Response Code
  resMsg
    string    Response Message
  result
    object    -
  result.order
    boolean    Indicates whether to subscribe to the product within the activity period. The options are as follows: false: no; true: yes
  result.type
    integer    Subscription type. The options are as follows: 0: free; 1: paid.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resCode": "0",
  "resMsg": "success",
  "result": {
    "order": false,
    "type": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
