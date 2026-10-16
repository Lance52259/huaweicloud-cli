# ShowMaintainWindows

The API is used to query the start time and end time of maintenance time windows.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/instances/maintain-windows`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud RabbitMQ ShowMaintainWindows --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  maintain_windows.[N].default
    boolean    Whether a maintenance time window is set to the default time segment.
  maintain_windows.[N].end
    string    End time of the maintenance time window.
  maintain_windows.[N].begin
    string    Start time of the maintenance time window.
  maintain_windows.[N].seq
    integer    Sequence number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "maintain_windows": [
    {
      "begin": "22",
      "default": false,
      "end": "02",
      "seq": 1
    },
    {
      "begin": "02",
      "default": true,
      "end": "06",
      "seq": 2
    },
    {
      "begin": "06",
      "default": false,
      "end": "10",
      "seq": 3
    },
    {
      "begin": "10",
      "default": false,
      "end": "14",
      "seq": 4
    },
    {
      "begin": "14",
      "default": false,
      "end": "18",
      "seq": 5
    },
    {
      "begin": "18",
      "default": false,
      "end": "22",
      "seq": 6
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
