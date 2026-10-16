# ListIpGroups

This API is used to query IP address groups.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/ip-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Specifies the number of resources on each page. If this parameter is not specified, the default value is **500**.
  --listener_id
    optional    string    query    Specifies the listener ID that is used to query the associated IP address group. If listener_id is specified, only the IP address group associated with the specified listener is returned.
  --marker
    optional    string    query    Specifies the ID of the resource from which pagination query starts, that is, the ID of the last resource on the previous page. If the parameter is not specified, only resources on the first page are queried.
    This parameter must be used together with **limit**.
```

## Examples

```bash
hcloud GA ListIpGroups --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ip_groups": [
    {
      "associated_listeners": [
        {
          "listener_id": "1b11747a-b139-492f-9692-2df0b1c87193",
          "type": "BLACK"
        }
      ],
      "created_at": "2019-01-08T01:21:37.151Z",
      "description": "ip-group description",
      "id": "e8996cd6-28cf-4ff2-951e-fa8ac895a6cd",
      "ip_list": [
        {
          "cidr": "127.0.0.0/24",
          "created_at": "2019-01-08T01:21:37.151Z",
          "description": "cidr description"
        }
      ],
      "name": "ip-group-name",
      "status": "ACTIVE",
      "updated_at": "2019-01-08T01:21:37.151Z"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "09e86f09-03fc-440e-8132-03f3e149e979"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
