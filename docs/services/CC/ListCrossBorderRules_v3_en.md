# ListCrossBorderRules

This API is used to query the cross-border rule list.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cross-border-rules`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
```

## Examples

```bash
hcloud CC ListCrossBorderRules/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info
    string    -
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  cross_border_rules
    array    List of cross-border rules.
  cross_border_rules.id
    string    -
  cross_border_rules.local_area_id
    string    -
  cross_border_rules.remote_area_id
    string    -
  cross_border_rules.is_cross_border
    boolean    Whether cross-border communications are required.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cross_border_rules": [
    {
      "id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "is_cross_border": true,
      "local_area_id": "Chinese-Mainland",
      "remote_area_id": "Chinese-Mainland"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
