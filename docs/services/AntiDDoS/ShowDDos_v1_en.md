# ShowDDos

Querying Configured Anti-DDoS Defense Policies

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/antiddos/{{floating_ip_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --floating_ip_id
    required    string    path    ID corresponding to the EIP of a user
  --ip
    optional    string    query    IP address
```

## Examples

```bash
hcloud AntiDDoS ShowDDos/v1 --cli-profile=profileName --project_id=value --floating_ip_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enable_L7
    boolean    whetHer l7 defense has been enabled
  traffic_pos_id
    integer    Position ID of traffic. The value ranges from 1 to 9 and 33 to 36.
  http_request_pos_id
    integer    Position ID of number of HTTP requests. The value ranges from 1 to 15 and 33 to 36.
  cleaning_access_pos_id
    integer    Position ID of access limit during cleaning,The value ranges from 1 to 8.
  app_type_id
    integer    Application type ID，possible values:
    - 0
    - 1
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_type_id": 1,
  "cleaning_access_pos_id": 8,
  "enable_L7": false,
  "http_request_pos_id": 8,
  "traffic_pos_id": 8
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
