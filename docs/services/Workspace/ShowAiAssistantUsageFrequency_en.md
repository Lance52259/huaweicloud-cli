# ShowAiAssistantUsageFrequency

Queries the user usage frequency statistics.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/users/ai-assistant/statistics/usage-frequency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --end_time
    required    string    query    End time. The value is in UTC format, for example, 2021-05-11T11:45:42Z.
  --start_time
    required    string    query    Start time. The value is in UTC format, for example, 2021-05-11T11:45:42Z.
  --count
    optional    integer    query    Number of users to return. By default, the statistics of the first 10 users are returned.
```

## Examples

```bash
hcloud Workspace ShowAiAssistantUsageFrequency --cli-profile=profileName --end_time=value --start_time=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].user_name
    string    Desktop username.
  users.[N].use_count
    integer    Number of usage counts.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "use_count": 10,
      "user_name": "623345XXX21545"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
